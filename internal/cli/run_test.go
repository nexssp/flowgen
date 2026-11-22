package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestRunRequiresCompleteGenerateArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := Run(context.Background(), []string{"generate"}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "--package") {
		t.Fatalf("Run() error = %v, want required flags diagnostic", err)
	}
}

func TestVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := Run(context.Background(), []string{"version"}, &stdout, &stderr); err != nil {
		t.Fatalf("Run(version) error = %v", err)
	}
	if !strings.Contains(stdout.String(), "nflow-genlib "+version) {
		t.Fatalf("version output = %q", stdout.String())
	}
}

func TestManifestActionsSelectFunctionsWhenFuncFlagsOmitted(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	manifestPath := filepath.Join(t.TempDir(), "nflow-genlib.yaml")
	if err := os.WriteFile(manifestPath, []byte("package: invalid/package\nnamespace: ignored\ndir: /does-not-exist\nout: /does-not-exist/generated.go\nactions:\n  FindUser:\n    name: fixture.find_user\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outputPath := filepath.Join(t.TempDir(), "genlib_generated.go")
	args := []string{
		"generate",
		"--package", "github.com/nexssp/flowgen/internal/fixturelib",
		"--namespace", "fixture",
		"--manifest", manifestPath,
		"--out", outputPath,
		"--dir", root,
	}
	var stdout, stderr bytes.Buffer
	if err := Run(context.Background(), args, &stdout, &stderr); err != nil {
		t.Fatalf("Run(generate from manifest) error = %v; stderr = %s", err, stderr.String())
	}
	generated, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "fixture.find_user") || !strings.Contains(stdout.String(), "generated 1 action(s)") {
		t.Fatalf("generated source or status does not show the manifest-selected action: %s", generated)
	}
}

func TestManifestSuppliesGenerationDefaults(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	definitionDir := filepath.Join(t.TempDir(), "definition")
	outputDir := filepath.Join(filepath.Dir(definitionDir), "output")
	if err := os.MkdirAll(definitionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(definitionDir, "nflow-genlib.yaml")
	outputPath := filepath.Join(outputDir, "genlib_generated.go")
	relativeRoot, err := filepath.Rel(definitionDir, root)
	if err != nil {
		t.Fatal(err)
	}
	relativeOutput, err := filepath.Rel(definitionDir, outputPath)
	if err != nil {
		t.Fatal(err)
	}
	manifestText := fmt.Sprintf("package: github.com/nexssp/flowgen/internal/fixturelib\ndir: %s\nout: %s\nactions:\n  FindUser:\n    name: fixture.find_user\n", strconv.Quote(relativeRoot), strconv.Quote(relativeOutput))
	if err := os.WriteFile(manifestPath, []byte(manifestText), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if err := Run(context.Background(), []string{"generate", "--manifest", manifestPath}, &stdout, &stderr); err != nil {
		t.Fatalf("Run(generate from definition) error = %v; stderr = %s", err, stderr.String())
	}
	generated, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "fixture.find_user") || !strings.Contains(stdout.String(), outputPath) {
		t.Fatalf("generated source or status does not show the manifest-selected action: %s", generated)
	}
}

func TestGenerateActionFragment(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	outputPath := filepath.Join(t.TempDir(), "fragment.go")
	args := []string{
		"generate",
		"--package", "github.com/nexssp/flowgen/internal/fixturelib",
		"--namespace", "extra",
		"--func", "Lookup",
		"--fragment",
		"--out", outputPath,
		"--dir", root,
	}
	var stdout, stderr bytes.Buffer
	if err := Run(context.Background(), args, &stdout, &stderr); err != nil {
		t.Fatalf("Run(generate fragment) error = %v; stderr = %s", err, stderr.String())
	}
	generated, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	source := string(generated)
	if !strings.Contains(source, "func GenlibExtraActions() []action.AnyAction") || !strings.Contains(source, `"extra.lookup"`) {
		t.Fatalf("generated action fragment is incomplete:\n%s", source)
	}
	if strings.Contains(source, "func init()") || strings.Contains(source, "func Bundle(") {
		t.Fatalf("generated action fragment contains bundle scaffolding:\n%s", source)
	}
	if strings.Contains(source, `"github.com/nexssp/flow/compiler"`) {
		t.Fatalf("generated action fragment contains an unused compiler import:\n%s", source)
	}
	if !strings.Contains(source, `errors "errors"`) || !strings.Contains(source, `xerr "github.com/nexssp/kernel/xerr"`) {
		t.Fatalf("error-returning action fragment is missing required imports:\n%s", source)
	}
	if !strings.Contains(stdout.String(), "as an action fragment") {
		t.Fatalf("generation status did not identify fragment output: %q", stdout.String())
	}
}

func TestGenerateFailureLeavesExistingOutputUntouched(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "..", ".."))
	outputPath := filepath.Join(t.TempDir(), "generated.go")
	previous := []byte("previous generated source\n")
	if err := os.WriteFile(outputPath, previous, 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{
		"generate",
		"--package", "github.com/nexssp/flowgen/internal/fixturelib",
		"--namespace", "catalog",
		"--func", "MissingFunction",
		"--out", outputPath,
		"--dir", root,
	}
	var stdout, stderr bytes.Buffer
	if err := Run(context.Background(), args, &stdout, &stderr); err == nil {
		t.Fatal("Run() unexpectedly succeeded for a missing function")
	}
	after, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(previous) {
		t.Fatalf("failed generation changed output to %q", after)
	}
}
