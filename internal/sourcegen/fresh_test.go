package sourcegen

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/nexssp/flowgen/internal/generator"
)

func TestRenderFreshBundleSourceIsTypedAndCompilerFree(t *testing.T) {
	spec := generator.BundleSpec{
		PackageName: "freshflow",
		ID:          "fees",
		Imports: []generator.ImportSpec{
			{Alias: "action", Path: "github.com/nexssp/kernel/action"},
			{Alias: "context", Path: "context"},
			{Alias: "compiler", Path: "github.com/nexssp/flow/compiler"},
			{Alias: "errors", Path: "errors"},
			{Alias: "genlib", Path: "example.com/fees"},
			{Alias: "xerr", Path: "github.com/nexssp/kernel/xerr"},
		},
		Actions: []generator.ActionSpec{{
			FunctionName: "Calculate", LibraryAlias: "genlib", Name: "fees.calculate",
			Description: "Calculate fees", RequestType: "genlib.FeeRequest", ResponseType: "genlib.FeeResult",
			HasContext: true, ReturnsError: true,
		}},
	}
	rendered, err := RenderFreshBundleSource(spec)
	if err != nil {
		t.Fatalf("RenderFreshBundleSource: %v", err)
	}
	source := string(rendered)
	if _, err := parser.ParseFile(token.NewFileSet(), "fresh_generated.go", source, parser.AllErrors); err != nil {
		t.Fatalf("generated fresh source does not parse: %v\n%s", err, source)
	}
	for _, forbidden := range []string{"github.com/nexssp/flow/compiler", "compiler.Bundle", "action.AnyAction"} {
		if strings.Contains(source, forbidden) {
			t.Errorf("fresh bundle contains legacy marker %q:\n%s", forbidden, source)
		}
	}
	for _, required := range []string{
		"type FeeRequest = genlib.FeeRequest",
		"type FeeResult = genlib.FeeResult",
		"func CalculateAction() *action.Builder[genlib.FeeRequest, genlib.FeeResult]",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("fresh bundle is missing %q:\n%s", required, source)
		}
	}
	for _, required := range []string{
		"type Binding struct",
		`Name: "fees.calculate"`,
		`Constructor: "CalculateAction"`,
		`RequestType: "FeeRequest"`,
		`ResponseType: "FeeResult"`,
	} {
		if !strings.Contains(source, required) {
			t.Errorf("fresh binding manifest is missing %q:\n%s", required, source)
		}
	}
	if strings.Contains(source, ".Build()\n}") {
		t.Errorf("fresh action constructor returns a built action instead of a typed Builder:\n%s", source)
	}
}

func TestRenderFreshBundleSourceRejectsDuplicateConstructors(t *testing.T) {
	spec := generator.BundleSpec{
		PackageName: "freshflow",
		ID:          "fees",
		Actions: []generator.ActionSpec{
			{FunctionName: "Calculate", LibraryAlias: "genlib", Name: "fees.one", RequestType: "genlib.Req", ResponseType: "genlib.Res"},
			{FunctionName: "Calculate", LibraryAlias: "genlib", Name: "fees.two", RequestType: "genlib.Req", ResponseType: "genlib.Res"},
		},
	}
	if _, err := RenderFreshBundleSource(spec); err == nil || !strings.Contains(err.Error(), "share constructor") {
		t.Fatalf("RenderFreshBundleSource duplicate constructor error = %v", err)
	}
}

func TestRenderFreshManifestIsDeterministicAndMatchesBindings(t *testing.T) {
	spec := generator.BundleSpec{
		PackageName: "freshflow",
		ID:          "fees",
		Actions: []generator.ActionSpec{{
			FunctionName: "Calculate", LibraryAlias: "genlib", Name: "fees.calculate",
			RequestType: "genlib.FeeRequest", ResponseType: "genlib.FeeResult",
		}},
		Types: []generator.TypeShape{{
			Name: "FeeRequest",
			Fields: []generator.TypeShapeField{
				{Name: "Subtotal", Type: "int"},
				{Name: "Tier", Type: "string"},
			},
		}},
	}
	first, err := RenderFreshManifest(spec)
	if err != nil {
		t.Fatalf("RenderFreshManifest: %v", err)
	}
	second, err := RenderFreshManifest(spec)
	if err != nil {
		t.Fatalf("RenderFreshManifest second call: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("fresh manifest output changed between identical calls")
	}
	for _, required := range []string{
		`"version": 1`,
		`"id": "fees"`,
		`"name": "fees.calculate"`,
		`"constructor": "CalculateAction"`,
		`"requestType": "FeeRequest"`,
		`"responseType": "FeeResult"`,
		`"types": [`,
		`"name": "FeeRequest"`,
		`"type": "int"`,
	} {
		if !strings.Contains(string(first), required) {
			t.Errorf("fresh manifest missing %q:\n%s", required, first)
		}
	}
}
