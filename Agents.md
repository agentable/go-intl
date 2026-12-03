# go-intl contributor guide

go-intl implements eight ECMA-402 Intl constructors in Go and ships the CLDR data they consume. Read the [usage guide](README.md) and the [specification index](SPECS/00-vision-and-scope.md).

## Commands

| Command | Scope |
| --- | --- |
| `task deps:update` | Update dependencies across the four workspace modules |
| `task test` | Run root-module tests with the race detector |
| `task lint` | Check module manifests and run the pinned linter |
| `task modules:verify` | Test and vet all four modules and check tidy diffs |
| `task conformance:verify` | Validate fixture coverage, skip lists, divergences, and Node witnesses |
| `task data:check` | Compare committed generated data with fresh generation |
| `task verify` | Run formatting, lint, race tests, module checks, conformance, data contracts, and vulnerability checks |

Use the Go toolchain declared in the module manifests. Test and generation tasks provision pinned CLDR packages through npm and SHA-256-verified IANA inputs through `task data:fetch`. When source navigation needs CodeGraph, run `task codegraph:source` and query the mirror at `.tmp/codegraph-source`.

## Workflow

1. Identify the ECMA-402 algorithm that owns the behavior. Start with [the specification](.references/ecma402/spec/) and the matching [project contract](SPECS/00-vision-and-scope.md).
2. For behavior changes, compare the relevant [FormatJS implementation](.references/formatjs/) and [Node/V8 behavior](.references/node/). Treat the pinned data profile as evidence for data-driven differences.
3. Start with a focused regression that exercises the caller's formatter. Run `task verify` once the focused change passes. Run `task data:check` when changing generation or generated inputs.
4. Refresh each affected contract and example when public behavior changes. Record accepted differences with the fixtures for the affected constructor.

## Boundaries

- Keep the root package thin. Public formatter packages own constructors, options, and formatting. Put shared locale negotiation, validation, and errors in the owning `internal/` packages.
- Keep formatter-specific options and part types in their public packages. Preserve structured error categories through `errors.Is` and `errors.As`.
- Resolve and copy options at construction. Preserve the read-only state of reusable formatters.
- Access generated payloads through the domain package under `internal/cldr/`. Modify data through the generator. Locale support comes from the payload a formatter can actually use.
- Keep ECMA-402 mathematical values in the decimal layer. Go numeric and time inputs use the bridges specified by their formatter. [Decimal contract](SPECS/21-number-math.md)
- When a result crosses the Go/JSON boundary, exercise omitted fields, explicit zero and the caller-owned returned value. [JSON records](SPECS/73-json-records.md) Keep specification prose in SPECS and generator inputs in the data toolchain. Report dependency defects instead of reimplementing the dependency.

## Dependency issues and release checks

File dependency defects as `reports/<dependency-name>.md`. Include the dependency version, trigger, expected and observed behavior, relevant error, and possible upstream fix.

The release set contains the root and the three generator modules under `tools/`. Release validation checks each module with `GOWORK=off` in addition to the workspace gate. Preserve published module checksums. [Workspace modules](go.work)

## Documentation skills

Use [agent-md-writing](.agents/skills/agent-md-writing/), [readme-writing](.agents/skills/readme-writing/), and [spec-writing](.agents/skills/spec-writing/) for their respective documents.
