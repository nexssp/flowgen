package sourcegen

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/nexssp/flowgen/internal/generator"
)

func TestRenderBundleSourceIsFormattedAndDeterministic(t *testing.T) {
	spec := generator.BundleSpec{
		PackageName: "nexssflow",
		ID:          "catalog",
		Imports:     []generator.ImportSpec{{Alias: "context", Path: "context"}},
		Actions: []generator.ActionSpec{
			{FunctionName: "Zeta", LibraryAlias: "genlib", Name: "catalog.zeta", RequestType: "genlib.Request", ResponseType: "genlib.Response"},
			{FunctionName: "Alpha", LibraryAlias: "genlib", Name: "catalog.alpha", Description: "A safe description", RequestType: "genlib.Request", ResponseType: "genlib.Response", HasContext: true},
		},
	}
	first, err := RenderBundleSource(spec)
	if err != nil {
		t.Fatalf("RenderBundleSource() error = %v", err)
	}
	second, err := RenderBundleSource(spec)
	if err != nil {
		t.Fatalf("RenderBundleSource() second call error = %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("RenderBundleSource() output changed between identical calls")
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", first, parser.AllErrors); err != nil {
		t.Fatalf("generated source does not parse: %v", err)
	}
	source := string(first)
	alphaIndex := strings.Index(source, `"catalog.alpha"`)
	zetaIndex := strings.Index(source, `"catalog.zeta"`)
	if alphaIndex < 0 || zetaIndex < 0 || alphaIndex > zetaIndex {
		t.Fatalf("actions were not sorted by canonical name:\n%s", source)
	}
	if !strings.Contains(source, `const ID = "catalog"`) || !strings.Contains(source, `.Description("A safe description")`) {
		t.Fatalf("bundle ID or manifest description missing:\n%s", source)
	}
}

func TestRenderActionsFragmentIsFormattedDeterministicAndComposable(t *testing.T) {
	spec := generator.BundleSpec{
		PackageName: "nexssflow",
		ID:          "catalog",
		Imports: []generator.ImportSpec{
			{Alias: "context", Path: "context"},
			{Alias: "errors", Path: "errors"},
			{Alias: "genlib", Path: "example.com/library"},
			{Alias: "xerr", Path: "github.com/nexssp/kernel/xerr"},
		},
		Actions: []generator.ActionSpec{{
			FunctionName: "FindUser", LibraryAlias: "genlib", Name: "catalog.find_user",
			RequestType: "genlib.Request", ResponseType: "genlib.Response", HasContext: true, ReturnsError: true,
		}},
	}
	first, err := RenderActionsFragment(spec)
	if err != nil {
		t.Fatalf("RenderActionsFragment() error = %v", err)
	}
	second, err := RenderActionsFragment(spec)
	if err != nil {
		t.Fatalf("RenderActionsFragment() second call error = %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("RenderActionsFragment() output changed between identical calls")
	}
	file, err := parser.ParseFile(token.NewFileSet(), "generated_fragment.go", first, parser.AllErrors)
	if err != nil {
		t.Fatalf("generated fragment does not parse: %v", err)
	}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && (function.Name.Name == "Bundle" || function.Name.Name == "init") {
			t.Fatalf("action fragment contains colliding %s declaration:\n%s", function.Name.Name, first)
		}
	}
	source := string(first)
	if !strings.Contains(source, "func GenlibCatalogActions() []action.AnyAction") || !strings.Contains(source, `"catalog.find_user"`) {
		t.Fatalf("action fragment is missing its composable helper or action:\n%s", source)
	}
	if !strings.Contains(source, `errors "errors"`) || !strings.Contains(source, `xerr "github.com/nexssp/kernel/xerr"`) {
		t.Fatalf("error-returning action fragment is missing required imports:\n%s", source)
	}
	if strings.Contains(source, `"github.com/nexssp/flow/compiler"`) {
		t.Fatalf("action fragment imports the bundle compiler:\n%s", source)
	}
}

func TestRenderBundleSourceRejectsInvalidInput(t *testing.T) {
	valid := generator.BundleSpec{
		PackageName: "nexssflow",
		ID:          "catalog",
		Actions: []generator.ActionSpec{{
			FunctionName: "Lookup", LibraryAlias: "genlib", Name: "catalog.lookup", RequestType: "genlib.Request", ResponseType: "genlib.Response",
		}},
	}
	tests := []struct {
		name string
		edit func(*generator.BundleSpec)
		want string
	}{
		{name: "invalid package name", edit: func(spec *generator.BundleSpec) { spec.PackageName = "not-valid" }, want: "invalid package name"},
		{name: "missing ID", edit: func(spec *generator.BundleSpec) { spec.ID = " " }, want: "bundle ID is required"},
		{name: "invalid action namespace", edit: func(spec *generator.BundleSpec) { spec.Actions[0].Name = "other.lookup" }, want: "not canonical"},
		{name: "duplicate action name", edit: func(spec *generator.BundleSpec) { spec.Actions = append(spec.Actions, spec.Actions[0]) }, want: "duplicate action name"},
		{name: "reserved import alias", edit: func(spec *generator.BundleSpec) {
			spec.Imports = []generator.ImportSpec{{Alias: "action", Path: "example.com/action"}}
		}, want: "duplicate import alias"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spec := valid
			spec.Actions = append([]generator.ActionSpec(nil), valid.Actions...)
			spec.Imports = append([]generator.ImportSpec(nil), valid.Imports...)
			test.edit(&spec)
			if _, err := RenderBundleSource(spec); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("RenderBundleSource() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestRenderBundleSourceEmitsSynthesizedResponseTypes(t *testing.T) {
	spec := generator.BundleSpec{
		PackageName: "nexssflow",
		ID:          "stats",
		Imports:     []generator.ImportSpec{{Alias: "genlib", Path: "example.com/library"}},
		Actions: []generator.ActionSpec{{
			FunctionName: "Stats", LibraryAlias: "genlib", Name: "stats.stats",
			RequestType: "genlib.Request", ResponseType: "stats_statsResult",
			MultiReturn: true, ResultCount: 2, ReturnsError: true,
		}},
		TypeDefs: []generator.TypeDef{{
			Name: "stats_statsResult",
			Fields: []generator.TypeDefField{
				{Name: "Value0", Type: "int"},
				{Name: "Value1", Type: "int"},
			},
		}},
	}
	first, err := RenderBundleSource(spec)
	if err != nil {
		t.Fatalf("RenderBundleSource() error = %v", err)
	}
	second, err := RenderBundleSource(spec)
	if err != nil {
		t.Fatalf("RenderBundleSource() second call error = %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("RenderBundleSource() output changed between identical calls")
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", first, parser.AllErrors); err != nil {
		t.Fatalf("generated source does not parse: %v", err)
	}
	source := string(first)
	if !strings.Contains(source, "type stats_statsResult struct") || !strings.Contains(source, "Value0 int") || !strings.Contains(source, "Value1 int") {
		t.Fatalf("synthesized response type missing:\n%s", source)
	}
	if !strings.Contains(source, "action.New[genlib.Request, stats_statsResult]") {
		t.Fatalf("multi-return expression missing:\n%s", source)
	}
}
