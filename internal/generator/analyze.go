package generator

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/types"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/nexssp/kernel/xerr"
	"golang.org/x/tools/go/packages"

	"github.com/nexssp/flowgen/internal/manifest"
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
		return BundleSpec{}, errors.New("package import path is required")
	}
	if err := ValidateNamespace(options.Namespace); err != nil {
		return BundleSpec{}, err
	}
	if len(options.Functions) == 0 {
		return BundleSpec{}, errors.New("at least one --func must be selected")
	}
	functions := append([]string(nil), options.Functions...)
	sort.Strings(functions)
	for i, name := range functions {
		if strings.TrimSpace(name) == "" {
			return BundleSpec{}, errors.New("function name must not be empty")
		}
		if i > 0 && functions[i-1] == name {
			return BundleSpec{}, fmt.Errorf("function %q was selected more than once", name)
		}
	}

	pkg, err := loadPackage(ctx, options)
	if err != nil {
		return BundleSpec{}, err
	}
	if pkg.PkgPath != "" {
		options.ImportPath = pkg.PkgPath
	}

	manifestValue := options.Manifest
	if manifestValue == nil {
		manifestValue = &manifest.Manifest{Actions: map[string]manifest.Action{}}
	}
	if allowlistErr := validateManifestAllowlist(manifestValue, functions); allowlistErr != nil {
		return BundleSpec{}, allowlistErr
	}

	functionsToGenerate, err := analyzeFunctions(pkg, options.ImportPath, functions)
	if err != nil {
		return BundleSpec{}, err
	}

	imports := newImportRegistry()
	imports.add(flowCompilerPath, "compiler")
	imports.core[flowCompilerPath] = true
	imports.add(kernelActionPath, "action")
	imports.core[kernelActionPath] = true
	imports.add("context", "context")
	if hasAnyErrorResult(functionsToGenerate) {
		imports.add("errors", "errors")
		imports.add(kernelXErrPath, "xerr")
	}
	libraryAlias := imports.add(options.ImportPath, "genlib")

	actions, typeDefs, err := buildActions(functionsToGenerate, options, pkg, manifestValue, imports, libraryAlias)
	if err != nil {
		return BundleSpec{}, err
	}
	return BundleSpec{
		PackageName: "nexssflow",
		ID:          options.Namespace,
		Imports:     imports.specs(),
		Actions:     actions,
		TypeDefs:    typeDefs,
		Types:       collectTypeShapes(functionsToGenerate, actions, imports),
	}, nil
}

func collectTypeShapes(functions []rawFunction, actions []ActionSpec, imports *importRegistry) []TypeShape {
	byName := make(map[string]TypeShape)
	seen := make(map[string]struct{})
	for index, function := range functions {
		collectTypeShape(function.requestType, imports, byName, seen)
		collectTypeShape(function.responseType, imports, byName, seen)
		for _, resultType := range function.multiResponse {
			collectTypeShape(resultType, imports, byName, seen)
		}
		if len(function.multiResponse) != 0 && index < len(actions) {
			shapeName := actions[index].ResponseType
			fields := make([]TypeShapeField, 0, len(function.multiResponse))
			for fieldIndex, resultType := range function.multiResponse {
				fields = append(fields, TypeShapeField{
					Name: fmt.Sprintf("Value%d", fieldIndex), Type: types.TypeString(resultType, imports.qualifier),
				})
			}
			byName[shapeName] = TypeShape{Name: shapeName, Fields: fields}
		}
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]TypeShape, 0, len(names))
	for _, name := range names {
		result = append(result, byName[name])
	}
	return result
}

func collectTypeShape(input types.Type, imports *importRegistry, byName map[string]TypeShape, seen map[string]struct{}) {
	if input == nil {
		return
	}
	t := types.Unalias(input)
	if pointer, ok := t.(*types.Pointer); ok {
		collectTypeShape(pointer.Elem(), imports, byName, seen)
		return
	}
	if slice, ok := t.(*types.Slice); ok {
		collectTypeShape(slice.Elem(), imports, byName, seen)
		return
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj() == nil || !named.Obj().Exported() {
		return
	}
	structure, ok := named.Underlying().(*types.Struct)
	if !ok {
		return
	}
	name := named.Obj().Name()
	if _, exists := seen[name]; exists {
		return
	}
	seen[name] = struct{}{}
	fields := make([]TypeShapeField, 0, structure.NumFields())
	for index := 0; index < structure.NumFields(); index++ {
		field := structure.Field(index)
		if !field.Exported() || reflect.StructTag(structure.Tag(index)).Get("json") == "-" {
			continue
		}
		fields = append(fields, TypeShapeField{
			Name: field.Name(), Type: types.TypeString(field.Type(), imports.qualifier),
		})
		collectTypeShape(field.Type(), imports, byName, seen)
	}
	byName[name] = TypeShape{Name: name, Fields: fields}
}

func loadPackage(ctx context.Context, options AnalyzeOptions) (*packages.Package, error) {
	loaded, err := packages.Load(&packages.Config{
		Context: ctx,
		Dir:     options.Directory,
		Mode:    packages.LoadAllSyntax,
	}, options.ImportPath)
	if err != nil {
		return nil, fmt.Errorf("load package %q: %w", options.ImportPath, err)
	}
	if len(loaded) != 1 {
		return nil, fmt.Errorf("load package %q: expected one package, found %d", options.ImportPath, len(loaded))
	}
	pkg := loaded[0]
	if pkg.Types == nil {
		return nil, fmt.Errorf("load package %q: type information is unavailable", options.ImportPath)
	}
	if len(pkg.Errors) > 0 {
		diagnostics := make([]string, len(pkg.Errors))
		for i, packageError := range pkg.Errors {
			diagnostics[i] = packageError.Error()
		}
		sort.Strings(diagnostics)
		return nil, fmt.Errorf("load package %q: %s", options.ImportPath, strings.Join(diagnostics, "; "))
	}
	if pkg.PkgPath != "" && !strings.HasPrefix(options.ImportPath, ".") && pkg.PkgPath != options.ImportPath {
		return nil, fmt.Errorf("load package %q: resolved unexpected package %q", options.ImportPath, pkg.PkgPath)
	}
	return pkg, nil
}

func validateManifestAllowlist(manifestValue *manifest.Manifest, functions []string) error {
	selected := make(map[string]struct{}, len(functions))
	for _, name := range functions {
		selected[name] = struct{}{}
	}
	for name := range manifestValue.Actions {
		if _, ok := selected[name]; !ok {
			return fmt.Errorf("manifest action %q is not in the explicit --func allowlist", name)
		}
	}
	return nil
}

type funcShape struct {
	requestType     types.Type
	responseType    types.Type
	multiResponse   []types.Type
	hasContext      bool
	trailingContext bool
	returnsError    bool
}

func analyzeFunctions(pkg *packages.Package, importPath string, functions []string) ([]rawFunction, error) {
	result := make([]rawFunction, 0, len(functions))
	for _, name := range functions {
		object := pkg.Types.Scope().Lookup(name)
		function, ok := object.(*types.Func)
		if !ok || function == nil {
			return nil, fmt.Errorf("package %q: selected %q is not a package-level function", importPath, name)
		}
		if !function.Exported() {
			return nil, fmt.Errorf("package %q: selected function %q is not exported", importPath, name)
		}
		signature, ok := function.Type().(*types.Signature)
		if !ok {
			return nil, fmt.Errorf("package %q function %q: unsupported signature %s", importPath, name, types.TypeString(function.Type(), nil))
		}
		shape, err := resolveFunctionShape(name, signature, importPath)
		if err != nil {
			return nil, err
		}
		result = append(result, rawFunction{
			name:            name,
			signature:       signature,
			requestType:     shape.requestType,
			responseType:    shape.responseType,
			multiResponse:   shape.multiResponse,
			hasContext:      shape.hasContext,
			trailingContext: shape.trailingContext,
			returnsError:    shape.returnsError,
		})
	}
	return result, nil
}

func parseRequestParams(signature *types.Signature) (requestType types.Type, hasContext, trailingContext bool, err error) {
	params := signature.Params()
	switch count := params.Len(); count {
	case 0:
		return nil, false, false, nil
	case 1:
		if isContextType(params.At(0).Type()) {
			return nil, true, false, nil
		}
		return params.At(0).Type(), false, false, nil
	case 2:
		first := params.At(0).Type()
		second := params.At(1).Type()
		switch {
		case isContextType(first) && !isContextType(second):
			return second, true, false, nil
		case !isContextType(first) && isContextType(second):
			return first, true, true, nil
		default:
			return nil, false, false, errors.New("multiple parameters are only supported when exactly one is context.Context")
		}
	default:
		return nil, false, false, errors.New("expected at most one request parameter and one context.Context")
	}
}

func resolveFunctionShape(name string, signature *types.Signature, importPath string) (funcShape, error) {
	shape := funcShape{}
	if signature.TypeParams() != nil && signature.TypeParams().Len() != 0 {
		return shape, unsupportedSignature(importPath, name, signature, "generic functions are not supported")
	}
	if signature.Variadic() {
		return shape, unsupportedSignature(importPath, name, signature, "variadic functions are not supported")
	}
	var paramErr error
	shape.requestType, shape.hasContext, shape.trailingContext, paramErr = parseRequestParams(signature)
	if paramErr != nil {
		return shape, unsupportedSignature(importPath, name, signature, paramErr.Error())
	}
	if shape.requestType != nil {
		if err := validateRootPayload(shape.requestType, name+" request"); err != nil {
			return shape, unsupportedSignature(importPath, name, signature, err.Error())
		}
	}

	results := signature.Results()
	if results.Len() < 1 {
		return shape, unsupportedSignature(importPath, name, signature, "expected at least one response value")
	}
	errorType := universeErrorType()
	shape.returnsError = types.Identical(types.Unalias(results.At(results.Len()-1).Type()), errorType)
	nonErrorCount := results.Len()
	if shape.returnsError {
		nonErrorCount--
	}
	if nonErrorCount == 0 {
		return shape, unsupportedSignature(importPath, name, signature, "expected at least one response value besides error")
	}
	for i := range nonErrorCount {
		if err := validateRootPayload(results.At(i).Type(), fmt.Sprintf("%s response %d", name, i+1)); err != nil {
			return shape, unsupportedSignature(importPath, name, signature, err.Error())
		}
	}
	if nonErrorCount == 1 {
		shape.responseType = results.At(0).Type()
	} else {
		shape.multiResponse = make([]types.Type, nonErrorCount)
		for i := range nonErrorCount {
			shape.multiResponse[i] = results.At(i).Type()
		}
	}
	return shape, nil
}

func hasAnyErrorResult(functions []rawFunction) bool {
	for _, function := range functions {
		if function.returnsError {
			return true
		}
	}
	return false
}

func buildActions(functionsToGenerate []rawFunction, options AnalyzeOptions, pkg *packages.Package, manifestValue *manifest.Manifest, imports *importRegistry, libraryAlias string) ([]ActionSpec, []TypeDef, error) {
	actions := make([]ActionSpec, 0, len(functionsToGenerate))
	typeDefs := make([]TypeDef, 0)
	seenNames := make(map[string]string, len(functionsToGenerate))
	for _, function := range functionsToGenerate {
		verb, err := SnakeCase(function.name)
		if err != nil {
			return nil, nil, fmt.Errorf("package %q function %q: %w", options.ImportPath, function.name, err)
		}
		name := CanonicalActionName(options.Namespace, verb)
		actionManifest := manifestValue.Actions[function.name]
		if actionManifest.Name != "" {
			name = actionManifest.Name
		}
		if !IsCanonicalActionName(name, options.Namespace) {
			return nil, nil, fmt.Errorf("package %q function %q: action name %q is not canonical for namespace %q", options.ImportPath, function.name, name, options.Namespace)
		}
		if previous, exists := seenNames[name]; exists {
			return nil, nil, fmt.Errorf("package %q: functions %q and %q resolve to duplicate action name %q", options.ImportPath, previous, function.name, name)
		}
		seenNames[name] = function.name

		requestText := "struct{}"
		if function.requestType != nil {
			requestText = types.TypeString(function.requestType, imports.qualifier)
		}
		var responseText string
		multiReturn := false
		resultCount := 0
		if function.multiResponse != nil {
			multiReturn = true
			resultCount = len(function.multiResponse)
			responseText = synthesizedResponseName(name)
			fields := make([]TypeDefField, resultCount)
			for i, resultType := range function.multiResponse {
				fields[i] = TypeDefField{Name: fmt.Sprintf("Value%d", i), Type: types.TypeString(resultType, imports.qualifier)}
			}
			typeDefs = append(typeDefs, TypeDef{Name: responseText, Fields: fields})
		} else {
			responseText = types.TypeString(function.responseType, imports.qualifier)
		}

		compiledRules, err := compileErrorRules(pkg, function.name, actionManifest.Errors, imports)
		if err != nil {
			return nil, nil, err
		}
		actions = append(actions, ActionSpec{
			FunctionName:    function.name,
			LibraryAlias:    libraryAlias,
			Name:            name,
			Description:     actionManifest.Description,
			RequestType:     requestText,
			ResponseType:    responseText,
			HasContext:      function.hasContext,
			TrailingContext: function.trailingContext,
			ReturnsError:    function.returnsError,
			ZeroArg:         function.requestType == nil,
			MultiReturn:     multiReturn,
			ResultCount:     resultCount,
			ErrorRules:      compiledRules,
		})
	}
	return actions, typeDefs, nil
}

func synthesizedResponseName(actionName string) string {
	var builder strings.Builder
	for _, segment := range strings.Split(actionName, ".") {
		if segment == "" {
			continue
		}
		builder.WriteString(strings.ToUpper(segment[:1]))
		builder.WriteString(segment[1:])
	}
	builder.WriteString("Result")
	return builder.String()
}

type rawFunction struct {
	name            string
	signature       *types.Signature
	requestType     types.Type
	responseType    types.Type
	multiResponse   []types.Type
	hasContext      bool
	trailingContext bool
	returnsError    bool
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
		return validateBasicScalar(value, input, location)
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
		return validateStructFields(value, location, seen)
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

func validateBasicScalar(value *types.Basic, input types.Type, location string) error {
	info := value.Info()
	if info&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) == 0 {
		return fmt.Errorf("%s uses unsupported scalar type %s", location, types.TypeString(input, nil))
	}
	return nil
}

func validateStructFields(value *types.Struct, location string, seen map[types.Type]bool) error {
	for i := range value.NumFields() {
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
}

func universeErrorType() types.Type {
	return types.Unalias(types.Universe.Lookup("error").Type())
}

func isContextType(input types.Type) bool {
	named, ok := types.Unalias(input).(*types.Named)
	return ok && named.Obj().Name() == "Context" && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "context"
}

func validateRootPayload(input types.Type, location string) error {
	t := types.Unalias(input)
	if pointer, ok := t.(*types.Pointer); ok {
		return validatePayloadType(pointer.Elem(), location, make(map[types.Type]bool))
	}
	return validatePayloadType(t, location, make(map[types.Type]bool))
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
	errorUnderlying, isInterface := types.Unalias(types.Universe.Lookup("error").Type()).Underlying().(*types.Interface)
	if !isInterface {
		return nil, errors.New("error type is not an interface type")
	}
	errorInterface := errorUnderlying.Complete()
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
			return nil, errors.New("only package-qualified exported symbols are supported")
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
		return nil, errors.New("only a package-level identifier or package-qualified symbol is supported")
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
	return nil, errors.New("type expression does not resolve in the loaded package")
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
