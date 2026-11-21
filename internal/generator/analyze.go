package generator

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/types"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/nexssp/kernel/xerr"
	"github.com/nexssp/nflow-genlib/internal/manifest"
	"golang.org/x/tools/go/packages"
)

const (
	flowCompilerPath = "github.com/nexssp/flow/compiler"
	kernelActionPath = "github.com/nexssp/kernel/action"
	kernelXErrPath   = "github.com/nexssp/kernel/xerr"
)

type AnalyzeOptions struct {
	ImportPath string
	Namespace  string
	Functions  []string
	Directory  string
	Manifest   *manifest.Manifest
}

func Analyze(ctx context.Context, options AnalyzeOptions) (BundleSpec, error) {
	if strings.TrimSpace(options.ImportPath) == "" {
		return BundleSpec{}, fmt.Errorf("package import path is required")
	}
	if err := ValidateNamespace(options.Namespace); err != nil {
		return BundleSpec{}, err
	}
	if len(options.Functions) == 0 {
		return BundleSpec{}, fmt.Errorf("at least one --func must be selected")
	}
	functions := append([]string(nil), options.Functions...)
	sort.Strings(functions)
	for i, name := range functions {
		if strings.TrimSpace(name) == "" {
			return BundleSpec{}, fmt.Errorf("function name must not be empty")
		}
		if i > 0 && functions[i-1] == name {
			return BundleSpec{}, fmt.Errorf("function %q was selected more than once", name)
		}
	}

	loaded, err := packages.Load(&packages.Config{
		Context: ctx,
		Dir:     options.Directory,
		Mode:    packages.LoadAllSyntax,
	}, options.ImportPath)
	if err != nil {
		return BundleSpec{}, fmt.Errorf("load package %q: %w", options.ImportPath, err)
	}
	if len(loaded) != 1 {
		return BundleSpec{}, fmt.Errorf("load package %q: expected one package, found %d", options.ImportPath, len(loaded))
	}
	pkg := loaded[0]
	if pkg.Types == nil {
		return BundleSpec{}, fmt.Errorf("load package %q: type information is unavailable", options.ImportPath)
	}
	if len(pkg.Errors) > 0 {
		diagnostics := make([]string, len(pkg.Errors))
		for i, packageError := range pkg.Errors {
			diagnostics[i] = packageError.Error()
		}
		sort.Strings(diagnostics)
		return BundleSpec{}, fmt.Errorf("load package %q: %s", options.ImportPath, strings.Join(diagnostics, "; "))
	}
	if pkg.PkgPath != "" && !strings.HasPrefix(options.ImportPath, ".") && pkg.PkgPath != options.ImportPath {
		return BundleSpec{}, fmt.Errorf("load package %q: resolved unexpected package %q", options.ImportPath, pkg.PkgPath)
	}
	if pkg.PkgPath != "" {
		options.ImportPath = pkg.PkgPath
	}

	manifestValue := options.Manifest
	if manifestValue == nil {
		manifestValue = &manifest.Manifest{Actions: map[string]manifest.Action{}}
	}
	selected := make(map[string]struct{}, len(functions))
	for _, name := range functions {
		selected[name] = struct{}{}
	}
	for name := range manifestValue.Actions {
		if _, ok := selected[name]; !ok {
			return BundleSpec{}, fmt.Errorf("manifest action %q is not in the explicit --func allowlist", name)
		}
	}

	functionsToGenerate := make([]rawFunction, 0, len(functions))
	for _, name := range functions {
		object := pkg.Types.Scope().Lookup(name)
		function, ok := object.(*types.Func)
		if !ok || function == nil {
			return BundleSpec{}, fmt.Errorf("package %q: selected %q is not a package-level function", options.ImportPath, name)
		}
		if !function.Exported() {
			return BundleSpec{}, fmt.Errorf("package %q: selected function %q is not exported", options.ImportPath, name)
		}
		signature, ok := function.Type().(*types.Signature)
		if !ok {
			return BundleSpec{}, fmt.Errorf("package %q function %q: unsupported signature %s", options.ImportPath, name, types.TypeString(function.Type(), nil))
		}
		if signature.TypeParams() != nil && signature.TypeParams().Len() != 0 {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, "generic functions are not supported")
		}
		if signature.Variadic() {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, "variadic functions are not supported")
		}
		if signature.Params().Len() < 1 || signature.Params().Len() > 2 {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, "expected one request parameter and an optional leading context.Context")
		}
		hasContext := signature.Params().Len() == 2
		requestParameter := signature.Params().At(0)
		if hasContext {
			contextType, ok := types.Unalias(signature.Params().At(0).Type()).(*types.Named)
			if !ok || contextType.Obj().Name() != "Context" || contextType.Obj().Pkg() == nil || contextType.Obj().Pkg().Path() != "context" {
				return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, "multiple parameters are only supported when the first is exactly context.Context")
			}
			requestParameter = signature.Params().At(1)
		}
		if _, ok := types.Unalias(requestParameter.Type()).(*types.Named); !ok {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, "request must be a named struct DTO value, not a pointer or anonymous type")
		}
		requestUnderlying := types.Unalias(requestParameter.Type()).Underlying()
		if _, ok := requestUnderlying.(*types.Struct); !ok {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, "request must be a named struct DTO value")
		}
		if err := validatePayloadType(requestParameter.Type(), name+" request", make(map[types.Type]bool)); err != nil {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, err.Error())
		}

		results := signature.Results()
		if results.Len() < 1 || results.Len() > 2 {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, "expected one response value and an optional trailing error")
		}
		responseType := results.At(0).Type()
		returnsError := results.Len() == 2
		if returnsError && !types.Identical(types.Unalias(results.At(1).Type()), types.Unalias(types.Universe.Lookup("error").Type())) {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, "the second result must be exactly error")
		}
		if err := validatePayloadType(responseType, name+" response", make(map[types.Type]bool)); err != nil {
			return BundleSpec{}, unsupportedSignature(options.ImportPath, name, signature, err.Error())
		}
		functionsToGenerate = append(functionsToGenerate, rawFunction{
			name:         name,
			signature:    signature,
			requestType:  requestParameter.Type(),
			responseType: responseType,
			hasContext:   hasContext,
			returnsError: returnsError,
		})
	}

	imports := newImportRegistry()
	imports.add(flowCompilerPath, "compiler")
	imports.core[flowCompilerPath] = true
	imports.add(kernelActionPath, "action")
	imports.core[kernelActionPath] = true
	imports.add("context", "context")
	hasAnyErrorResult := false
	for _, function := range functionsToGenerate {
		if function.returnsError {
			hasAnyErrorResult = true
			break
		}
	}
	if hasAnyErrorResult {
		imports.add("errors", "errors")
		imports.add(kernelXErrPath, "xerr")
	}
	libraryAlias := imports.add(options.ImportPath, "genlib")

	actions := make([]ActionSpec, 0, len(functionsToGenerate))
	seenNames := make(map[string]string, len(functionsToGenerate))
	for _, function := range functionsToGenerate {
		verb, err := SnakeCase(function.name)
		if err != nil {
			return BundleSpec{}, fmt.Errorf("package %q function %q: %w", options.ImportPath, function.name, err)
		}
		name := CanonicalActionName(options.Namespace, verb)
		actionManifest := manifestValue.Actions[function.name]
		if actionManifest.Name != "" {
			name = actionManifest.Name
		}
		if !IsCanonicalActionName(name, options.Namespace) {
			return BundleSpec{}, fmt.Errorf("package %q function %q: action name %q is not canonical for namespace %q", options.ImportPath, function.name, name, options.Namespace)
		}
		if previous, exists := seenNames[name]; exists {
			return BundleSpec{}, fmt.Errorf("package %q: functions %q and %q resolve to duplicate action name %q", options.ImportPath, previous, function.name, name)
		}
		seenNames[name] = function.name

		requestText := types.TypeString(function.requestType, imports.qualifier)
		responseText := types.TypeString(function.responseType, imports.qualifier)
		compiledRules, err := compileErrorRules(pkg, function.name, actionManifest.Errors, imports)
		if err != nil {
			return BundleSpec{}, err
		}
		actions = append(actions, ActionSpec{
			FunctionName: function.name,
			LibraryAlias: libraryAlias,
			Name:         name,
			Description:  actionManifest.Description,
			RequestType:  requestText,
			ResponseType: responseText,
			HasContext:   function.hasContext,
			ReturnsError: function.returnsError,
			ErrorRules:   compiledRules,
		})
	}
	return BundleSpec{
		PackageName: "nexssflow",
		ID:          options.Namespace,
		Imports:     imports.specs(),
		Actions:     actions,
	}, nil
}

type rawFunction struct {
	name         string
	signature    *types.Signature
	requestType  types.Type
	responseType types.Type
	hasContext   bool
	returnsError bool
}

func unsupportedSignature(packagePath, name string, signature *types.Signature, reason string) error {
	return fmt.Errorf("package %q function %q has unsupported signature %s: %s", packagePath, name, types.TypeString(signature, nil), reason)
}

func validatePayloadType(input types.Type, location string, seen map[types.Type]bool) error {
	t := types.Unalias(input)
	if seen[t] {
		return nil
	}
	seen[t] = true
	switch value := t.(type) {
	case *types.Basic:
		info := value.Info()
		if info&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) == 0 {
			return fmt.Errorf("%s uses unsupported scalar type %s", location, types.TypeString(input, nil))
		}
		return nil
	case *types.Named:
		if value.TypeParams() != nil && value.TypeParams().Len() != 0 || value.TypeArgs() != nil && value.TypeArgs().Len() != 0 {
			return fmt.Errorf("%s uses unsupported generic type %s", location, types.TypeString(input, nil))
		}
		if value.Obj() == nil || !value.Obj().Exported() {
			return fmt.Errorf("%s uses unexported named type %s that cannot be referenced from the generated package", location, types.TypeString(input, nil))
		}
		return validatePayloadType(value.Underlying(), location, seen)
	case *types.Pointer:
		return fmt.Errorf("%s uses unsupported pointer type %s", location, types.TypeString(input, nil))
	case *types.Array:
		return validatePayloadType(value.Elem(), location+" element", seen)
	case *types.Slice:
		return validatePayloadType(value.Elem(), location+" element", seen)
	case *types.Map:
		if !isStringType(value.Key()) {
			return fmt.Errorf("%s uses a map with non-string key type %s", location, types.TypeString(value.Key(), nil))
		}
		return validatePayloadType(value.Elem(), location+" map value", seen)
	case *types.Struct:
		for i := 0; i < value.NumFields(); i++ {
			field := value.Field(i)
			if !field.Exported() {
				continue
			}
			if reflect.StructTag(value.Tag(i)).Get("json") == "-" {
				continue
			}
			if err := validatePayloadType(field.Type(), location+" field "+field.Name(), seen); err != nil {
				return err
			}
		}
		return nil
	case *types.Interface:
		return fmt.Errorf("%s uses unsupported interface type %s", location, types.TypeString(input, nil))
	case *types.Signature:
		return fmt.Errorf("%s uses unsupported function type", location)
	case *types.Chan:
		return fmt.Errorf("%s uses unsupported channel type", location)
	case *types.TypeParam:
		return fmt.Errorf("%s uses unsupported generic type parameter %s", location, value.Obj().Name())
	default:
		return fmt.Errorf("%s uses unsupported type %s", location, types.TypeString(input, nil))
	}
}

func isStringType(input types.Type) bool {
	t := types.Unalias(input)
	if named, ok := t.(*types.Named); ok {
		t = named.Underlying()
	}
	basic, ok := t.(*types.Basic)
	return ok && basic.Kind() == types.String
}

func compileErrorRules(pkg *packages.Package, functionName string, input []manifest.ErrorRule, imports *importRegistry) ([]ErrorRule, error) {
	if len(input) == 0 {
		return nil, nil
	}
	errorInterface := types.Unalias(types.Universe.Lookup("error").Type()).Underlying().(*types.Interface).Complete()
	seen := make(map[string]struct{}, len(input))
	result := make([]ErrorRule, 0, len(input))
	for index, rule := range input {
		kindConstant, ok := errorKindConstant(rule.Kind)
		if !ok {
			return nil, fmt.Errorf("package %q function %q manifest error rule %d: unsupported xerr kind %q", pkg.PkgPath, functionName, index+1, rule.Kind)
		}
		compiled := ErrorRule{KindConstant: kindConstant, MessageLiteral: strconv.Quote(rule.Message)}
		if rule.Is != "" {
			object, err := resolveErrorValue(pkg, rule.Is)
			if err != nil {
				return nil, fmt.Errorf("package %q function %q manifest error rule %d: resolve is reference %q: %w", pkg.PkgPath, functionName, index+1, rule.Is, err)
			}
			if object.Type() == nil || !types.AssignableTo(object.Type(), errorInterface) {
				return nil, fmt.Errorf("package %q function %q manifest error rule %d: is reference %q does not have a type assignable to error", pkg.PkgPath, functionName, index+1, rule.Is)
			}
			if object.Pkg() == nil {
				return nil, fmt.Errorf("package %q function %q manifest error rule %d: is reference %q has no package-level symbol", pkg.PkgPath, functionName, index+1, rule.Is)
			}
			alias := imports.add(object.Pkg().Path(), object.Pkg().Name())
			compiled.MatchKind = "is"
			compiled.Matcher = alias + "." + object.Name()
			if object.Pkg().Path() == pkg.PkgPath {
				compiled.Matcher = imports.add(pkg.PkgPath, "genlib") + "." + object.Name()
			}
		} else {
			targetType, err := resolveErrorTargetType(pkg, rule.As)
			if err != nil {
				return nil, fmt.Errorf("package %q function %q manifest error rule %d: resolve as type %q: %w", pkg.PkgPath, functionName, index+1, rule.As, err)
			}
			if !types.Implements(targetType, errorInterface) {
				return nil, fmt.Errorf("package %q function %q manifest error rule %d: as target type %q does not implement error", pkg.PkgPath, functionName, index+1, rule.As)
			}
			compiled.MatchKind = "as"
			compiled.Matcher = types.TypeString(targetType, imports.qualifier)
		}
		key := compiled.MatchKind + ":" + compiled.Matcher
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("package %q function %q manifest error rule %d: duplicate or ambiguous %s rule %q", pkg.PkgPath, functionName, index+1, compiled.MatchKind, rule.Is+rule.As)
		}
		seen[key] = struct{}{}
		result = append(result, compiled)
	}
	return result, nil
}

func errorKindConstant(value string) (string, bool) {
	for _, kind := range xerr.AllKinds() {
		if string(kind) == value {
			return "xerr.Kind" + value, true
		}
	}
	return "", false
}

func resolveErrorValue(pkg *packages.Package, expression string) (types.Object, error) {
	node, err := parser.ParseExpr(expression)
	if err != nil {
		return nil, fmt.Errorf("invalid Go reference: %w", err)
	}
	switch value := node.(type) {
	case *ast.Ident:
		object := pkg.Types.Scope().Lookup(value.Name)
		if object == nil || !object.Exported() {
			return nil, fmt.Errorf("%q is not an exported package-level symbol", value.Name)
		}
		return object, nil
	case *ast.SelectorExpr:
		qualifier, ok := value.X.(*ast.Ident)
		if !ok {
			return nil, fmt.Errorf("only package-qualified exported symbols are supported")
		}
		importedPackage, ok := packageImportForAlias(pkg, qualifier.Name)
		if !ok {
			return nil, fmt.Errorf("%q is not an unambiguous package import alias", qualifier.Name)
		}
		object := importedPackage.Scope().Lookup(value.Sel.Name)
		if object == nil || !object.Exported() {
			return nil, fmt.Errorf("package import %q has no exported symbol %q", qualifier.Name, value.Sel.Name)
		}
		return object, nil
	default:
		return nil, fmt.Errorf("only a package-level identifier or package-qualified symbol is supported")
	}
}

func packageImportForAlias(pkg *packages.Package, alias string) (*types.Package, bool) {
	var result *types.Package
	for _, file := range pkg.Syntax {
		for _, importSpec := range file.Imports {
			importPath, err := strconv.Unquote(importSpec.Path.Value)
			if err != nil {
				continue
			}
			packageName := ""
			var imported *types.Package
			if importSpec.Name != nil {
				packageName = importSpec.Name.Name
				if object, ok := pkg.TypesInfo.Defs[importSpec.Name].(*types.PkgName); ok {
					imported = object.Imported()
				}
			} else if object, ok := pkg.TypesInfo.Implicits[importSpec].(*types.PkgName); ok {
				packageName = object.Name()
				imported = object.Imported()
			}
			if packageName != alias {
				continue
			}
			if imported == nil {
				return nil, false
			}
			if imported.Path() != importPath {
				return nil, false
			}
			if result != nil && result.Path() != imported.Path() {
				return nil, false
			}
			result = imported
		}
	}
	return result, result != nil
}

func resolveErrorTargetType(pkg *packages.Package, expression string) (types.Type, error) {
	if _, err := parser.ParseExpr(expression); err != nil {
		return nil, fmt.Errorf("invalid Go type expression: %w", err)
	}
	for _, file := range pkg.Syntax {
		value, err := types.Eval(pkg.Fset, pkg.Types, file.Pos(), expression)
		if err == nil && value.IsType() && value.Type != nil {
			return types.Unalias(value.Type), nil
		}
	}
	return nil, fmt.Errorf("type expression does not resolve in the loaded package")
}

type importRegistry struct {
	byPath  map[string]string
	byAlias map[string]string
	core    map[string]bool
}

func newImportRegistry() *importRegistry {
	return &importRegistry{
		byPath:  make(map[string]string),
		byAlias: make(map[string]string),
		core:    make(map[string]bool),
	}
}

func (registry *importRegistry) add(path, preferred string) string {
	if alias, exists := registry.byPath[path]; exists {
		return alias
	}
	base := sanitizeAlias(preferred)
	if base == "" || base == "_" {
		base = "pkg"
	}
	alias := base
	for suffix := 2; ; suffix++ {
		previous, exists := registry.byAlias[alias]
		if !exists || previous == path {
			break
		}
		alias = fmt.Sprintf("%s%d", base, suffix)
	}
	registry.byPath[path] = alias
	registry.byAlias[alias] = path
	return alias
}

func (registry *importRegistry) qualifier(pkg *types.Package) string {
	if pkg == nil {
		return ""
	}
	return registry.add(pkg.Path(), pkg.Name())
}

func (registry *importRegistry) specs() []ImportSpec {
	paths := make([]string, 0, len(registry.byPath))
	for path := range registry.byPath {
		if !registry.core[path] {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	result := make([]ImportSpec, 0, len(paths))
	for _, path := range paths {
		result = append(result, ImportSpec{Alias: registry.byPath[path], Path: path})
	}
	return result
}

func sanitizeAlias(value string) string {
	var result strings.Builder
	for _, current := range value {
		if current >= 'a' && current <= 'z' || current >= 'A' && current <= 'Z' || current >= '0' && current <= '9' || current == '_' {
			result.WriteRune(current)
		}
	}
	alias := result.String()
	if alias == "" || alias[0] >= '0' && alias[0] <= '9' {
		return "pkg"
	}
	return alias
}
