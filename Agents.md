# go-intl contributor guide

go-intl implements eight ECMA-402 Intl constructors in Go and ships the CLDR data they consume. Read the [usage guide](README.md) and the [specification index](SPECS/00-vision-and-scope.md).

## Commands

| Command | Scope |
| --- | --- |
| `task deps:update` | Tidy root and `tools` modules and sync `go.work` |
| `task test` | Run offline root-module tests in parallel with `-race` |
| `task lint` | Check module manifests and run pinned `golangci-lint` on root and `tools` |
| `task modules:verify` | Test (`-race` on root with `GOWORK=off`), vet, and check tidy diffs for root and `tools` |
| `task conformance:verify` | Validate fixture coverage, divergences, and Node v26 witnesses |
| `task data:verify` | Regenerate CLDR + plural data and compare byte-for-byte with committed files |
| `task verify` | Run formatting, lint, module checks, conformance, data contracts, and vulnerability checks |

Use the Go toolchain declared in `go.mod`. Day-to-day `task test` runs completely offline with zero npm or network dependencies. Data regeneration (`task data` / `task data:verify`) provisions pinned CLDR packages through npm and SHA-256-verified IANA inputs through `task data:fetch`.

## Workflow

1. Identify the ECMA-402 algorithm that owns the behavior. Start with [the specification](.references/ecma402/spec/) and the matching [project contract](SPECS/00-vision-and-scope.md).
2. For behavior changes, compare the relevant [FormatJS implementation](.references/formatjs/) and [Node/V8 behavior](.references/node/). Treat the pinned data profile as evidence for data-driven differences.
3. Start with a focused regression that exercises the caller's formatter. Run `task verify` once the focused change passes. Run `task data:verify` when changing generation or generated inputs.
4. Refresh each affected contract and example when public behavior changes. Record accepted differences with the fixtures for the affected constructor.

## Boundaries

- Keep root `package intl` zero-dependency (importing only `errors`, `fmt`, and `strings`). Public formatter packages own constructors (`New` / `NewForLocales`), value `Options`, `AppendFormat`/`Format`, and `Supported*` accessors. Put shared locale negotiation, validation, and pure decimal formatting in `internal/`.
- Keep formatter-specific options and part types in their public packages. Preserve structured error categories through `errors.Is` and `errors.AsType[*intl.Error]`.
- Resolve and copy options at construction. Preserve the read-only state of reusable formatters.
- Access generated payloads through the domain package under `internal/cldr/`. Modify data only through `tools/gen-cldr` (`task data`). Locale support comes from the payload a formatter can actually use.
- Keep ECMA-402 mathematical values in `decimal` / `internal/decimal`. Go numeric and time inputs use the bridges specified by their formatter. [Decimal contract](SPECS/21-number-math.md)
- When a result crosses the Go/JSON boundary, exercise omitted fields, explicit zero and the caller-owned returned value. [JSON records](SPECS/73-json-records.md) Keep specification prose in SPECS and generator inputs in `./tools`. Report dependency defects instead of reimplementing the dependency.

## Dependency issues and release checks

File dependency defects as `reports/<dependency-name>.md`. Include the dependency version, trigger, expected and observed behavior, relevant error, and possible upstream fix.

The workspace has two modules: the publishable zero-dependency root module (`.`) and the private unpublished tooling module (`./tools`). Release validation checks root with `GOWORK=off` in addition to the workspace gate. Preserve published root module checksums. [Workspace modules](go.work)

## Documentation skills

Use [agent-md-writing](.agents/skills/agent-md-writing/), [readme-writing](.agents/skills/readme-writing/), and [spec-writing](.agents/skills/spec-writing/) for their respective documents.
