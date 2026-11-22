# Generic Go-to-Flow bridge design

## Recommendation

Keep FlowGen as a small compile-time generator from selected Go APIs to Flow actions. “Generic” should mean that it can load and wrap suitable packages from different consumer modules, not that it guesses how to expose every Go value or becomes a general-purpose code-generation framework.

For each explicitly selected operation, FlowGen should emit ordinary, formatted Go source that calls the Go API directly through Kernel's typed `action.New[Request, Response]` wrapper. Preserve the action context when the function accepts `context.Context`, and map errors only through explicit manifest rules plus the existing safe fallback. Do not add runtime reflection, dynamic dispatch, arbitrary snippets, or automatic export of every public symbol.

The two useful output forms are a complete Flow bundle (including its bundle factory and registration) and an action-list helper for adding generated actions to an adapter that already owns those things. The current `--fragment` work is a general integration mode: it should work for any compatible package, not encode Repo or srcpack behavior.

## Smallest useful architecture

Keep the current linear pipeline and avoid a plugin framework:

1. **Select and load:** the manifest is the explicit allowlist and supplies Flow-facing action metadata. Load the chosen Go package with `go/packages`; resolve selected symbols and types with `go/types`.
2. **Validate and lower:** accept only signatures and payloads with defined Flow input/output semantics. Lower each accepted operation to the existing typed action model, including canonical action naming and opt-in error mappings.
3. **Emit:** render either the complete bundle or composable action list as Go source, format it, and atomically replace the output only after successful validation.

These are useful conceptual boundaries, but they do not require separate public packages or a generic backend interface today. FlowGen has one target—Flow actions—and should keep Flow/Kernel policy in the Flow-facing part of the pipeline. Extract a target-neutral analysis package only when a concrete second consumer justifies it.

## API boundary

Keep the current request-DTO contract as the stable MVP: an explicitly selected exported package-level, non-generic, non-variadic function takes one named struct value, optionally after `context.Context`, and returns one payload plus an optional `error`. JSON-compatible payloads are validated before source is written. This is narrow by design: generated code stays direct and statically typed, and an adapter author controls how a project's domain API becomes a Flow request and response.

For APIs that do not fit that shape—especially methods on stateful receivers—a project can provide a small package-level adapter function and let FlowGen generate the Flow-facing wrapper. That is not a Repo-specific exception; it is the safe Go boundary for any API whose construction, ownership, or resource lifetime cannot be inferred from a method signature.

Do not instantiate receivers implicitly, retain them in generated globals, or claim that arbitrary methods are safe to call. A future method binding must declare how a receiver is obtained, how long it lives, how concurrent actions share it, how cancellation works, and how cleanup runs. Pointer, interface, stream, and other resource-shaped payloads likewise need explicit semantics rather than permissive code generation.

## Staged roadmap

1. **Lock down the portable Flow contract.** Finish and test the generic bundle/fragment outputs against an unrelated consumer module, not only FlowGen's internal fixtures. Verify that the generated package and output location are usable in a consumer module; decide whether `nexssflow` is a fixed convention or a configurable package name before expanding the CLI. Keep output deterministic and failures non-destructive.
2. **Reduce wrappers only for common stateless functions.** If real users need to expose scalar or multi-argument package functions directly, add a deliberately small signature extension that lowers named parameters to a generated request DTO and calls the original function with those fields. Define JSON field names, ignored/blank parameter names, context placement, supported types, and diagnostics first. Do not add implicit conversions. Test generated code by compiling and executing it in a consumer fixture.
3. **Design method support separately.** Add it only with an explicit receiver/factory and lifetime contract, including concurrency and cleanup. Do not fold receiver construction into ordinary function bindings or special-case a particular library.
4. **Add richer types or another output target only for a concrete need.** Pointers, interfaces, streams, and handles require defined serialization and ownership rules. A second backend may justify a neutral intermediate model; until then, avoid speculative abstractions and template/plugin systems.

## Acceptance checks

A general FlowGen change should demonstrate that a manifest can target a package outside FlowGen, that generated code builds in that consumer's module, and that a small runtime fixture verifies direct calls, context propagation, error behavior, deterministic output, and safe failure. Generated source should remain reviewable Go; users should not need to inspect or debug a runtime reflection engine.
