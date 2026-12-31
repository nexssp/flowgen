package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/nexssp/flowgen/internal/generator"
	"github.com/nexssp/flowgen/internal/manifest"
	"github.com/nexssp/flowgen/internal/output"
	"github.com/nexssp/flowgen/internal/sourcegen"
)

const (
	version      = "0.1.0"
	targetLegacy = "legacy"
	targetFresh  = "fresh"
)

type stringList []string

func (list *stringList) String() string { return fmt.Sprint([]string(*list)) }
func (list *stringList) Set(value string) error {
	*list = append(*list, value)
	return nil
}

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stderr)
		return errors.New("expected a command")
	}
	switch args[0] {
	case "generate":
		return runGenerate(ctx, args[1:], stdout, stderr)
	case "version":
		_, err := fmt.Fprintln(stdout, "nflowgen", version)
		return err
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

type generateConfig struct {
	importPath   string
	namespace    string
	manifestPath string
	directory    string
	outputPath   string
	fragment     bool
	target       string
}

func runGenerate(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var cfg generateConfig
	var functions stringList
	flags.StringVar(&cfg.importPath, "package", "", "override Go package import path from --manifest")
	flags.StringVar(&cfg.namespace, "namespace", "", "override canonical NFlow action namespace from --manifest")
	flags.Var(&functions, "func", "exported function to expose (repeatable; or select functions with --manifest)")
	flags.StringVar(&cfg.manifestPath, "manifest", "", "YAML generation definition and action metadata")
	flags.StringVar(&cfg.outputPath, "out", "", "override generated Go file path (default: mode-specific file in nexssflow/ under --dir)")
	flags.StringVar(&cfg.directory, "dir", "", "override consumer module or workspace directory from --manifest")
	flags.BoolVar(&cfg.fragment, "fragment", false, "generate an action-list helper without a bundle or registration")
	flags.StringVar(&cfg.target, "target", targetLegacy, "generation target: legacy (compiler.Bundle) or fresh (typed Kernel bundle for flow_fresh)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if err := validateGenerateOptions(&cfg, flags.Args()); err != nil {
		return err
	}

	manifestValue, err := applyManifest(&cfg)
	if err != nil {
		return err
	}
	if pathErr := finalizePaths(&cfg); pathErr != nil {
		return pathErr
	}
	if len(functions) == 0 && manifestValue != nil {
		functions = append(functions, manifestFunctions(manifestValue)...)
	}
	if len(functions) == 0 {
		return errors.New("at least one --func or an action in --manifest is required")
	}

	bundle, err := generator.Analyze(ctx, generator.AnalyzeOptions{
		ImportPath: cfg.importPath,
		Namespace:  cfg.namespace,
		Functions:  functions,
		Directory:  cfg.directory,
		Manifest:   manifestValue,
	})
	if err != nil {
		return err
	}
	source, err := renderBundle(&cfg, bundle)
	if err != nil {
		return err
	}
	if writeErr := output.WriteAtomic(cfg.outputPath, source); writeErr != nil {
		return writeErr
	}
	if manifestErr := writeFreshManifest(cfg, bundle); manifestErr != nil {
		return manifestErr
	}
	mode := ""
	if cfg.fragment {
		mode = " as an action fragment"
	} else if cfg.target == targetFresh {
		mode = " as a fresh typed bundle"
	}
	_, err = fmt.Fprintf(stdout, "generated %d action(s)%s in %s\n", len(bundle.Actions), mode, cfg.outputPath)
	return err
}

func validateGenerateOptions(cfg *generateConfig, positional []string) error {
	if len(positional) != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", positional)
	}
	if cfg.target == "" {
		cfg.target = targetLegacy
	}
	if cfg.target != targetLegacy && cfg.target != targetFresh {
		return fmt.Errorf("unsupported target %q (expected legacy or fresh)", cfg.target)
	}
	if cfg.target == targetFresh && cfg.fragment {
		return errors.New("--fragment is only supported by the legacy target")
	}
	return nil
}

func writeFreshManifest(cfg generateConfig, bundle generator.BundleSpec) error {
	if cfg.target != targetFresh {
		return nil
	}
	manifestSource, err := sourcegen.RenderFreshManifest(bundle)
	if err != nil {
		return err
	}
	manifestPath := filepath.Join(filepath.Dir(cfg.outputPath), "freshflow.json")
	return output.WriteAtomic(manifestPath, manifestSource)
}

func applyManifest(cfg *generateConfig) (*manifest.Manifest, error) {
	if cfg.manifestPath == "" {
		return &manifest.Manifest{Actions: map[string]manifest.Action{}}, nil
	}
	file, err := os.Open(cfg.manifestPath)
	if err != nil {
		return nil, fmt.Errorf("open manifest %q: %w", cfg.manifestPath, err)
	}
	decoded, decodeErr := manifest.Decode(file)
	closeErr := file.Close()
	if decodeErr != nil {
		return nil, decodeErr
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close manifest %q: %w", cfg.manifestPath, closeErr)
	}
	manifestAbsolutePath, err := filepath.Abs(cfg.manifestPath)
	if err != nil {
		return nil, fmt.Errorf("resolve manifest path %q: %w", cfg.manifestPath, err)
	}
	manifestDirectory := filepath.Dir(manifestAbsolutePath)
	if cfg.importPath == "" {
		cfg.importPath = decoded.Package
		if cfg.importPath == "" {
			cfg.importPath = "./library"
		}
	}
	if cfg.namespace == "" {
		cfg.namespace = decoded.Namespace
		if cfg.namespace == "" {
			cfg.namespace = manifestNamespace(decoded)
		}
	}
	if cfg.directory == "" {
		cfg.directory = decoded.Dir
		if cfg.directory == "" {
			cfg.directory = manifestDirectory
		} else if !filepath.IsAbs(cfg.directory) {
			cfg.directory = filepath.Join(manifestDirectory, cfg.directory)
		}
	}
	if cfg.outputPath == "" && decoded.Out != "" {
		cfg.outputPath = decoded.Out
		if !filepath.IsAbs(cfg.outputPath) {
			cfg.outputPath = filepath.Join(manifestDirectory, cfg.outputPath)
		}
	}
	return decoded, nil
}

func finalizePaths(cfg *generateConfig) error {
	if cfg.directory == "" {
		cfg.directory = "."
	}
	if cfg.outputPath == "" {
		fileName := "genlib_generated.go"
		if cfg.fragment {
			fileName = "genlib_" + cfg.namespace + "_actions.go"
		} else if cfg.target == targetFresh {
			fileName = "fresh_generated.go"
		}
		directory := "nexssflow"
		if cfg.target == targetFresh {
			directory = "freshflow"
		}
		cfg.outputPath = filepath.Join(cfg.directory, directory, fileName)
	}
	if cfg.importPath == "" || cfg.namespace == "" {
		return errors.New("--package and --namespace are required when they cannot be read from --manifest")
	}
	return nil
}

func manifestFunctions(manifestValue *manifest.Manifest) []string {
	functions := make([]string, 0, len(manifestValue.Actions))
	for functionName := range manifestValue.Actions {
		functions = append(functions, functionName)
	}
	sort.Strings(functions)
	return functions
}

func renderBundle(cfg *generateConfig, bundle generator.BundleSpec) ([]byte, error) {
	if cfg.target == targetFresh {
		bundle.PackageName = "freshflow"
		return sourcegen.RenderFreshBundleSource(bundle)
	}
	render := sourcegen.RenderBundleSource
	if cfg.fragment {
		render = sourcegen.RenderActionsFragment
	}
	return render(bundle)
}

func manifestNamespace(actionManifest *manifest.Manifest) string {
	namespace := ""
	for _, action := range actionManifest.Actions {
		name := strings.TrimSpace(action.Name)
		prefix, _, found := strings.Cut(name, ".")
		if !found || prefix == "" {
			continue
		}
		if namespace != "" && namespace != prefix {
			return ""
		}
		namespace = prefix
	}
	return namespace
}

func printUsage(writer io.Writer) {
	_, _ = fmt.Fprintln(writer, `nflowgen generates typed Flow bundles from selected Go functions.

Usage:
  nflowgen generate [--manifest FILE] [--package IMPORT_PATH] [--namespace NAME] [--func Func ...] [--fragment] [--target legacy|fresh] [--out FILE] [--dir DIR]
  nflowgen version

The generate command only exposes explicitly selected exported package functions. A manifest may supply package, namespace, directory, output, and action metadata; command-line flags override manifest settings. When --func is omitted, action keys in --manifest are the explicit allowlist. With a manifest, package defaults to ./library, namespace is inferred from action names, and directory defaults to the manifest's directory. Output defaults to nexssflow/genlib_generated.go for a bundle or nexssflow/genlib_<namespace>_actions.go with --fragment. The fragment exports Genlib<Namespace>Actions() for appending to an existing action library and does not generate Bundle() or init(). With --target fresh, output defaults to freshflow/fresh_generated.go and emits typed Kernel action constructors plus nominal type aliases and a Binding manifest for flow_fresh, without importing github.com/nexssp/flow/compiler.`)
}
