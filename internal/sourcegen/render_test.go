package sourcegen

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/nexssp/nflow-genlib/internal/generator"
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
