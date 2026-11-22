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

const version = "0.1.0"

type stringList []string

func (list *stringList) String() string { return fmt.Sprint([]string(*list)) }
func (list *stringList) Set(value string) error {
	*list = append(*list, value)
	return nil
}

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stderr)
		return fmt.Errorf("expected a command")
	}
	switch args[0] {
	case "generate":
		return runGenerate(ctx, args[1:], stdout, stderr)
	case "version":
		_, err := fmt.Fprintln(stdout, "nflow-genlib", version)
		return err
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runGenerate(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var importPath, namespace, manifestPath, outputPath, directory string
	var fragmentOutput bool
	var functions stringList
	flags.StringVar(&importPath, "package", "", "override Go package import path from --manifest")
	flags.StringVar(&namespace, "namespace", "", "override canonical NFlow action namespace from --manifest")
	flags.Var(&functions, "func", "exported function to expose (repeatable; or select functions with --manifest)")
	flags.StringVar(&manifestPath, "manifest", "", "YAML generation definition and action metadata")
	flags.StringVar(&outputPath, "out", "", "override generated Go file path (default: mode-specific file in nexssflow/ under --dir)")
	flags.StringVar(&directory, "dir", "", "override consumer module or workspace directory from --manifest")
	flags.BoolVar(&fragmentOutput, "fragment", false, "generate an action-list helper without a bundle or registration")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}
	var actionManifest *manifest.Manifest
	if manifestPath != "" {
		file, err := os.Open(manifestPath)
		if err != nil {
			return fmt.Errorf("open manifest %q: %w", manifestPath, err)
		}
		decoded, decodeErr := manifest.Decode(file)
		closeErr := file.Close()
		if decodeErr != nil {
			return decodeErr
		}
		if closeErr != nil {
			return fmt.Errorf("close manifest %q: %w", manifestPath, closeErr)
		}
		actionManifest = decoded
		manifestAbsolutePath, err := filepath.Abs(manifestPath)
		if err != nil {
			return fmt.Errorf("resolve manifest path %q: %w", manifestPath, err)
		}
		manifestDirectory := filepath.Dir(manifestAbsolutePath)
		if importPath == "" {
			importPath = decoded.Package
			if importPath == "" {
				importPath = "./library"
			}
		}
		if namespace == "" {
			namespace = decoded.Namespace
			if namespace == "" {
				namespace = manifestNamespace(decoded)
			}
		}
		if directory == "" {
			directory = decoded.Dir
			if directory == "" {
				directory = manifestDirectory
			} else if !filepath.IsAbs(directory) {
				directory = filepath.Join(manifestDirectory, directory)
			}
		}
		if outputPath == "" && decoded.Out != "" {
			outputPath = decoded.Out
			if !filepath.IsAbs(outputPath) {
				outputPath = filepath.Join(manifestDirectory, outputPath)
			}
		}
	}
	if directory == "" {
		directory = "."
	}
	if outputPath == "" {
		fileName := "genlib_generated.go"
		if fragmentOutput {
			fileName = "genlib_" + namespace + "_actions.go"
		}
		outputPath = filepath.Join(directory, "nexssflow", fileName)
	}
	if importPath == "" || namespace == "" {
		return fmt.Errorf("--package and --namespace are required when they cannot be read from --manifest")
	}
	if len(functions) == 0 && actionManifest != nil {
		for functionName := range actionManifest.Actions {
			functions = append(functions, functionName)
		}
		sort.Strings(functions)
	}
	if len(functions) == 0 {
		return fmt.Errorf("at least one --func or an action in --manifest is required")
	}

	bundle, err := generator.Analyze(ctx, generator.AnalyzeOptions{
		ImportPath: importPath,
		Namespace:  namespace,
		Functions:  functions,
		Directory:  directory,
		Manifest:   actionManifest,
	})
	if err != nil {
		return err
	}
	render := sourcegen.RenderBundleSource
	if fragmentOutput {
		render = sourcegen.RenderActionsFragment
	}
	source, err := render(bundle)
	if err != nil {
		return err
	}
	if err := output.WriteAtomic(outputPath, source); err != nil {
		return err
	}
	mode := ""
	if fragmentOutput {
		mode = " as an action fragment"
	}
	_, err = fmt.Fprintf(stdout, "generated %d action(s)%s in %s\n", len(bundle.Actions), mode, outputPath)
	return err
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
	_, _ = fmt.Fprintln(writer, `nflow-genlib generates typed Flow bundles from selected Go functions.

Usage:
  nflow-genlib generate [--manifest FILE] [--package IMPORT_PATH] [--namespace NAME] [--func Func ...] [--fragment] [--out FILE] [--dir DIR]
  nflow-genlib version

The generate command only exposes explicitly selected exported package functions. A manifest may supply package, namespace, directory, output, and action metadata; command-line flags override manifest settings. When --func is omitted, action keys in --manifest are the explicit allowlist. With a manifest, package defaults to ./library, namespace is inferred from action names, and directory defaults to the manifest's directory. Output defaults to nexssflow/genlib_generated.go for a bundle or nexssflow/genlib_<namespace>_actions.go with --fragment. The fragment exports Genlib<Namespace>Actions() for appending to an existing action library and does not generate Bundle() or init().`)
}
