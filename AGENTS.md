# Project Overview & Stack

Confire (`go.rtnl.ai/confire`) is a configuration management library for services and distributed systems. It populates a user-defined struct from `default` struct tags and then environment variables, and validates the result. `confire.Process(prefix, &conf)` is the main entry point. Configuration files are planned but not implemented. It is a library only: there are no binaries.

- These packages must be dependency free, with the exception of `golang.org/x` and `go.rtnl.ai/x`, do not add a new dependency to go.mod.
- Language: Go 1.27+ (see `go.mod` for the exact version; CI uses the same version via `go-version-file`)

## Layout

- `confire.go`, `options.go`: `Process`, `MustProcess` and the `NoDefaults`, `NoEnv` and `NoValidate` options.
- `errors.go`: helpers to inspect confire errors, and re-exports of the `errors` constructors.
- `errors/`: sentinel errors, `ParseError`, `InvalidConfig`, `ValidationErrors` and `Join`.
- `defaults/`: sets fields from `default` tags.
- `env/`: sets fields from environment variables (ported from `kelseyhightower/envconfig`). `Gather` computes the variable names.
- `validate/`: `required` and `validate` tags and the `Validator` interface.
- `parse/`: converts strings into field types; defines `Decoder` and `Setter`. Used by `defaults` and `env`.
- `internal/structs/`: reflection helpers (adapted from `fatih/structs`).
- `internal/walk/`: iterates over the fields of a struct and its nested structs.
- `structs/`: deprecated aliases of `internal/structs`. Do not import it in this module.
- `usage/`: prints the environment variables a config accepts. Golden files are in `usage/testdata/`.
- `merge/`: experimental merging of non-zero values from one struct into another.
- `contest/`: exported helpers for setting, clearing and asserting environment variables in tests.

## Commands

- Test all: `go test -race ./...`
- Benchmarks: `go test -run '^$' -bench . ./...` (compare runs of `-count 10` with `benchstat`)
- Lint & format: `staticcheck ./...` and `gofmt -s -w .`
- Build: `go build ./...`
- Tidy modules: `go mod tidy`
- Vulnerability scan: `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`
- Lint workflows: `actionlint .github/workflows/*.yaml`
- CI is defined in `.github/workflows/test.yaml`, which runs the Go lint (staticcheck) and Go test jobs on pull requests and on pushes to `main` and `v*`.
- Spelling: `cspell.json` holds the project word list; add legitimate new words there.

## Go Conventions

- Dependency free code, only rely on the standard library, `go.rtnl.ai/x` and `golang.org/x`.
- Where possible use generics to implement library code.
- Always pass `context.Context` as the first parameter in I/O or network functions.
- Use `any` instead of `interface{}`.
- Do not use `errors.New` inside of functions, instead define errors as variables in the `errors` subpackage and return the variable.
- Wrap a sentinel error with `%w` when adding context to it.
- Import errors only from `go.rtnl.ai/confire/errors`, not the standard library `errors`. It re-exports `New`, `Is`, `As`, `AsType` and `Fmt` (`fmt.Errorf`); add a re-export there if another is needed. The exception is the `errors` package itself.
- Each package with a package comment keeps it at the top of its main file; exported identifiers get godoc comments.
- Provide a `Must*` variant that panics where a `Process` function is commonly called at startup.
- Update this file when project conventions change.

## Library Behavior

- `confire.Process` runs defaults, then environment, then validation. Each stage can also be used on its own.
- Struct tags: `default`, `env` (or `envconfig`), `split_words`, `required`, `validate`, `ignored`, `desc`. Document a new or changed tag in `README.md`.
- `defaults`, `env.Gather` and `validate.Gather` traverse structs with `internal/walk`, which handles nil pointers, nested and embedded structs, and recursive types. Change traversal there; each caller only decides which fields to skip, attach and descend into.
- `parse` tries `Decoder`, `Setter`, `encoding.TextUnmarshaler` and `encoding.BinaryUnmarshaler`, in that order, before parsing by kind.
- This is a public library: treat changes to exported identifiers, tags, environment variable names and error types as breaking changes.
- Update `README.md` when public behavior changes.

## Testing Rules

- Co-locate unit tests (`*_test.go`) next to implementation files.
- Use external test packages (`package foo_test`) unless a test needs unexported identifiers.
- `usage` output is compared against golden files in `usage/testdata/`, where spaces are written as `·`. Update them when the output or the test's config struct changes.
- Use `contest.Env` or `t.Setenv` for environment variables so that tests restore the environment.
- Prefer table-driven tests using `t.Run` subtests.
- Add a regression test for every bug fix when practical.
- Use `go.rtnl.ai/x/assert` for assertion statements in tests
- Every require assertion must have a message explaining why the assertion is needed or what the assertion is testing for.

## PR Instructions

- If working on a Shortcut story, make sure the branch is `sc-XXXX/feature` where XXXX is the story number and feature is a slugified short description of the feature.
- If working on a Shortcut story, make sure `FIXES SC-XXXX` is in the body of the git commit message.
- When working on a story, make sure it is added to the current sprint and assigned an owner if it doesn't have one, and move it to the "Working on it" column in Shortcut. Ensure all stories being worked on have an effort estimate of 1, 2, 3, 5, 8, or 13 points.
- Use conventional commits to describe the type of change, prefix the PR title with [FEAT] for features or [FIX] for bug fixes. You can also use the [CHORE], [DOCS], [STYLE], [REFACTOR], [PERF], and [TEST] prefixes where appropriate.
- Fill in `.github/pull_request_template.md` for the PR description.
- Always run `staticcheck ./...` and `go test -race ./...` before committing.

## Git and attribution

- Don't stage or commit anything unless I explicitly ask you to.
- Never add attribution to commits, pull requests, or drafted text. That means no "Generated with ..." footers and no Co-Authored-By trailers.
- Never commit secrets such as `.env` files or local `*.db` databases.

# Improve these instructions

Suggest improvements only when a task reveals a concrete, reusable gap or conflict. Explain the proposed change and ask before editing unless already requested. Otherwise stay silent: do not announce "no improvements," invent suggestions, or repeat guidance already captured here. Keep this general so that any local or remote agent can use it as a reference, no matter the provider.
