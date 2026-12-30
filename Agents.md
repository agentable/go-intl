# go-intl contributor guide

go-intl implements eight ECMA-402 Intl constructors in Go and ships their
CLDR data. Start with the [receipt example](README.md) and the
[specification index](SPECS/00-vision-and-scope.md).

## Commands

Run commands from this directory with the toolchain in [go.mod](go.mod).
The [workspace](go.work) contains the public root module and the private
[`tools` module](tools/go.mod). Keep the root free of external dependencies
and preserve its published checksums.

[`task help`](Taskfile.yml) lists the available tasks. `task fmt:check` checks
formatting without rewriting Go files.

| Command | Scope |
| --- | --- |
| `go test ./numberformat -run '^TestSupportedLocalesOf$'` | Example of a focused public API test |
| `task test` | Run offline race tests for the root module |
| `task lint` | Check manifests and run the pinned linter on both modules |
| `task modules:verify` | Check tidy diffs, vet, and test both modules. Run root checks with `GOWORK=off` and root tests with `-race` |
| `task build:size` | Compare binary sizes for constructors, unit and time zone enumeration, and NumberFormat rendering |
| `task conformance:verify` | Validate fixture metadata, recorded differences, and required Node observations |
| `task conformance:witness` | Check files for the active Node major version without replaying Intl calls |
| `task conformance:replay` | Run the original Node cases in UTC, including recorded differences |
| `task data:contract` | Test the bundled data without regenerating it |
| `task data:verify` | Regenerate data in a temporary directory and compare it byte for byte with committed files |
| `task verify` | Format code, then run lint, module checks, conformance, data contracts, and vulnerability checks |
| `task deps:update` | Tidy both modules and sync `go.work` |

The coverage report counts all fixtures. Go tests skip originals with
accepted differences and run their independent witnesses. Node replay
also runs the original observations. Count Go passes and skips from the
test results separately.

For first-use costs, run one benchmark iteration per fresh process, for
example `go test ./listformat -run '^$' -bench '^BenchmarkListFormat_New$' -benchmem -benchtime=1x -count=1`.
This measures `New` with a string tag. Run `BenchmarkListFormat_NewForLocales`
in a separate process to measure construction with a parsed list.
For repeated construction, use `-benchtime=1000x -count=10` and report
the first batch separately when it includes initial data loading.

For digital duration construction, use `BenchmarkDurationFormat_NewDigital`
in a fresh process. The `UnitPrograms_New` cases warm up shared data first.
For binary sizes, compare the build environment in `task build:size`.
The report shows `none` for empty `GOFLAGS` or the first eight bytes of
its SHA-256 digest in hex to keep linker arguments out of the output.

CI runs `task conformance:replay` with Node 26.15.0. Use the same version
when updating Node fixtures.
It reports the runtime versions and the source of any mismatch. Check the
recorded Node and ICU versions before changing an expectation. The command
does not rewrite files or change which cases Go runs.

Use `task data` to replace the generated tables. Both `task data` and
`task data:verify` fetch pinned CLDR packages through npm and verify the IANA
archive against its SHA-256 digest. Run `task data:verify` separately after
changes to the generator or its inputs.

For offline vulnerability checks, set `GOVULNDB` to the `file://` URL of a
trusted, current Go vulnerability database. The default is `https://vuln.go.dev`.

Before tagging a release, confirm that [Go CI](.github/workflows/ci.yml)
succeeded on the exact commit to tag. If a run is missing or skipped,
dispatch the workflow on that branch and check the resulting commit SHA
and conclusion before proceeding.

## Workflow

1. Identify the ECMA-402 algorithm that owns the behavior. Start with [the specification](.references/ecma402/spec/) and the matching [project contract](SPECS/00-vision-and-scope.md).
2. For behavior changes, compare the relevant [FormatJS implementation](.references/formatjs/) and [Node/V8 behavior](.references/node/). Treat the pinned data profile as evidence for data-driven differences.
3. Reproduce the problem through the caller's formatter. Test observable behavior and generated data. Keep prose in `SPECS/` and avoid tests that only repeat it.
4. Update affected contracts and examples. Record accepted differences with the constructor's fixtures. During development, run only focused checks for the affected packages or test cases. Run the full test suite and verification with `task verify` only at the end of the task, before reporting completion.

## Boundaries

- Keep shared errors and enums in [`intl`](SPECS/60-facade.md). Import only `errors`, `fmt`, and `strings` there. Preserve error inspection with `errors.Is` and `errors.AsType[*intl.Error]`.
- Each public package owns its constructors, options, operations, parts, and supported values. Resolve and copy options at construction so concurrent callers can safely reuse formatters.
- Share locale negotiation, validation, and arithmetic in `internal/`. Keep mathematical values in [`decimal` and `internal/decimal`](SPECS/21-number-math.md). Follow each formatter's rules for Go numeric and time inputs.
- Access [generated data](SPECS/50-cldr-data.md) through its domain package in `internal/cldr/`. Advertise only locales that the data can serve. Keep generation inputs in `tools/` and update tables only through `task data`.
- Test [JSON records](SPECS/73-json-records.md) for omission, explicit zeros, and caller ownership of mutable results.
- Keep [experimental resource matching](SPECS/80-x-modules.md) in `x/localematcher`. Match only resources the application supplies.

## Dependency issues

Report a dependency defect in `reports/<dependency-name>.md` and leave the
fix to the dependency. Include its version, trigger, expected and observed
behavior, relevant error, and possible upstream fix.

## Agent skills

| Skill | When to use |
| --- | --- |
| [code-simplifying](.agents/skills/code-simplifying/SKILL.md) | Simplify names and control flow without changing behavior. |
| [modernizing](.agents/skills/modernizing/SKILL.md) | Use language and standard library features supported by the module's Go version. |
| [go-best-practices](.agents/skills/go-best-practices/SKILL.md) | Check Go naming, error handling, interfaces, and tests. |
| [code-review](.agents/skills/code-review/SKILL.md) | Review the diff for correctness, regressions, and missing tests. |
