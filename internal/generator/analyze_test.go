package generator

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nexssp/flowgen/internal/manifest"
)

const fixtureImportPath = "github.com/nexssp/flowgen/internal/fixturelib"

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
		{function: "BadMultiple", want: "multiple parameters are only supported"},
		{function: "BadVariadic", want: "variadic functions are not supported"},
		{function: "BadGeneric", want: "generic functions are not supported"},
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

func TestAnalyzeSupportsExtendedSignatures(t *testing.T) {
	root := moduleRoot(t)
	tests := []struct {
		name             string
		function         string
		wantZeroArg      bool
		wantMultiReturn  bool
		wantHasContext   bool
		wantTrailingCtx  bool
		wantReturnsError bool
		wantTypeDefs     int
	}{
		{name: "scalar request/response", function: "Greet"},
		{name: "zero-argument", function: "Version", wantZeroArg: true},
		{name: "zero-argument with error", function: "CurrentVersion", wantZeroArg: true, wantReturnsError: true},
		{name: "multiple return values", function: "SplitScore", wantMultiReturn: true, wantTypeDefs: 1},
		{name: "multiple return values with error", function: "Stats", wantMultiReturn: true, wantReturnsError: true, wantTypeDefs: 1},
		{name: "pointer request/response", function: "FixName"},
		{name: "trailing context", function: "TrailingEcho", wantHasContext: true, wantTrailingCtx: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Analyze(context.Background(), AnalyzeOptions{
				ImportPath: fixtureImportPath,
				Namespace:  "ext",
				Functions:  []string{test.function},
				Directory:  root,
			})
			if err != nil {
				t.Fatalf("Analyze(%s) error = %v", test.function, err)
			}
			if len(got.Actions) != 1 {
				t.Fatalf("Analyze(%s) actions = %d, want 1", test.function, len(got.Actions))
			}
			action := got.Actions[0]
			if action.ZeroArg != test.wantZeroArg {
				t.Fatalf("Analyze(%s) ZeroArg = %v, want %v", test.function, action.ZeroArg, test.wantZeroArg)
			}
			if action.MultiReturn != test.wantMultiReturn {
				t.Fatalf("Analyze(%s) MultiReturn = %v, want %v", test.function, action.MultiReturn, test.wantMultiReturn)
			}
			if action.HasContext != test.wantHasContext {
				t.Fatalf("Analyze(%s) HasContext = %v, want %v", test.function, action.HasContext, test.wantHasContext)
			}
			if action.TrailingContext != test.wantTrailingCtx {
				t.Fatalf("Analyze(%s) TrailingContext = %v, want %v", test.function, action.TrailingContext, test.wantTrailingCtx)
			}
			if action.ReturnsError != test.wantReturnsError {
				t.Fatalf("Analyze(%s) ReturnsError = %v, want %v", test.function, action.ReturnsError, test.wantReturnsError)
			}
			if len(got.TypeDefs) != test.wantTypeDefs {
				t.Fatalf("Analyze(%s) TypeDefs = %d, want %d", test.function, len(got.TypeDefs), test.wantTypeDefs)
			}
			if test.wantMultiReturn {
				for _, td := range got.TypeDefs {
					if len(td.Fields) != action.ResultCount {
						t.Fatalf("Analyze(%s) type %s has %d fields, want %d", test.function, td.Name, len(td.Fields), action.ResultCount)
					}
				}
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
