package generator

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nexssp/nflow-genlib/internal/manifest"
)

const fixtureImportPath = "github.com/nexssp/nflow-genlib/internal/fixturelib"

func TestAnalyzeFixturePackage(t *testing.T) {
	root := moduleRoot(t)
	got, err := Analyze(context.Background(), AnalyzeOptions{
		ImportPath: fixtureImportPath,
		Namespace:  "catalog",
		Functions:  []string{"FindUser", "EchoContext", "Lookup", "Echo", "ImportedFailure"},
		Directory:  root,
		Manifest: &manifest.Manifest{Actions: map[string]manifest.Action{
			"FindUser": {
				Name:        "catalog.find_user",
				Description: "Find a user",
				Errors: []manifest.ErrorRule{
					{Is: "ErrUserNotFound", Kind: "NotFound", Message: "User not found"},
					{As: "*ValidationError", Kind: "Validation", Message: "Invalid request"},
				},
			},
			"ImportedFailure": {
				Errors: []manifest.ErrorRule{
					{Is: "catalog.ErrDependency", Kind: "Unavailable", Message: "Dependency unavailable"},
					{As: "*catalog.DependencyError", Kind: "Database", Message: "Dependency failure"},
				},
			},
		}},
	})
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if got.ID != "catalog" || got.PackageName != "nexssflow" || len(got.Actions) != 5 {
		t.Fatalf("Analyze() bundle = %#v", got)
	}
	if len(got.Imports) < 4 {
		t.Fatalf("expected deterministic context, errors, xerr, and library imports; got %#v", got.Imports)
	}
	for _, action := range got.Actions {
		if action.FunctionName == "FindUser" {
			if !action.HasContext || !action.ReturnsError || action.Name != "catalog.find_user" || len(action.ErrorRules) != 2 {
				t.Fatalf("FindUser action = %#v", action)
			}
		}
		if action.FunctionName == "ImportedFailure" {
			if action.HasContext || !action.ReturnsError || action.Name != "catalog.imported_failure" || len(action.ErrorRules) != 2 {
				t.Fatalf("ImportedFailure action = %#v", action)
			}
			if !strings.Contains(action.ErrorRules[0].Matcher, ".ErrDependency") || !strings.Contains(action.ErrorRules[1].Matcher, ".DependencyError") {
				t.Fatalf("imported error references were not resolved: %#v", action.ErrorRules)
			}
		}
	}
}

func TestAnalyzeRejectsInvalidSelectionsAndManifestReferences(t *testing.T) {
	root := moduleRoot(t)
	tests := []struct {
		name      string
		functions []string
		manifest  *manifest.Manifest
		want      string
	}{
		{name: "missing function", functions: []string{"NoSuchFunction"}, want: "not a package-level function"},
		{name: "duplicate function", functions: []string{"Echo", "Echo"}, want: "selected more than once"},
		{name: "unselected manifest entry", functions: []string{"Echo"}, manifest: &manifest.Manifest{Actions: map[string]manifest.Action{"Lookup": {}}}, want: "not in the explicit --func allowlist"},
		{name: "unknown kind", functions: []string{"FindUser"}, manifest: &manifest.Manifest{Actions: map[string]manifest.Action{"FindUser": {Errors: []manifest.ErrorRule{{Is: "ErrUserNotFound", Kind: "NoSuchKind", Message: "safe"}}}}}, want: "unsupported xerr kind"},
		{name: "unknown sentinel", functions: []string{"FindUser"}, manifest: &manifest.Manifest{Actions: map[string]manifest.Action{"FindUser": {Errors: []manifest.ErrorRule{{Is: "NotAnError", Kind: "NotFound", Message: "safe"}}}}}, want: "not an exported package-level symbol"},
		{name: "non-error as target", functions: []string{"FindUser"}, manifest: &manifest.Manifest{Actions: map[string]manifest.Action{"FindUser": {Errors: []manifest.ErrorRule{{As: "string", Kind: "NotFound", Message: "safe"}}}}}, want: "does not implement error"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Analyze(context.Background(), AnalyzeOptions{
				ImportPath: fixtureImportPath,
				Namespace:  "catalog",
				Functions:  test.functions,
				Directory:  root,
				Manifest:   test.manifest,
			})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Analyze() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestAnalyzeRejectsUnsupportedSignaturesAndPayloads(t *testing.T) {
	root := moduleRoot(t)
	tests := []struct {
		function string
		want     string
	}{
		{function: "BadZero", want: "expected one request parameter"},
		{function: "BadMultiple", want: "multiple parameters are only supported"},
		{function: "BadRequestPointer", want: "named struct DTO value"},
		{function: "BadResponsePointer", want: "unsupported pointer type"},
		{function: "BadVariadic", want: "variadic functions are not supported"},
		{function: "BadGeneric", want: "generic functions are not supported"},
		{function: "BadResult", want: "second result must be exactly error"},
		{function: "BadPayload", want: "unsupported pointer type"},
	}
	for _, test := range tests {
		t.Run(test.function, func(t *testing.T) {
			_, err := Analyze(context.Background(), AnalyzeOptions{
				ImportPath: fixtureImportPath,
				Namespace:  "catalog",
				Functions:  []string{test.function},
				Directory:  root,
			})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Analyze() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root not found: %v", err)
	}
	return root
}
