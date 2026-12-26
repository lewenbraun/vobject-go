# Go Code Rules (vobject)

Mandatory before editing any `.go` file. Style baseline is the
golang-code-style and golang-naming skills; this file adds project rules.

## Hard gates

Every change must pass `make check` (go vet + golangci-lint + tests + build).
Configured limits are law, not suggestions:

- funlen: max 40 lines / 25 statements per function — split instead of nolint.
  Aim far lower: most functions are 3–10 lines
- gocyclo: max 12, nestif: max 4
- goconst: no string literal repeated 3+ times — make it a typed constant
- errcheck: every error is either handled, wrapped with `%w`, or explicitly
  discarded as `_ =` (only for best-effort side effects)

## Language rules

- Enums: `type Kind string` + const block for values that are persisted or
  printed as text. Integer enums (`iota`) MUST get their String() from
  stringer via `go generate`
- All user-facing strings, errors and identifiers: **English**. Error texts
  that the PHP original prints are copied verbatim, the Go side never
  rewords them
- Doc comments on every exported package, type, function, method and
  constant are mandatory (revive `exported` and `package-comments`): one
  or two sentences saying what it is for, starting with its name. No other
  comments: never explain *how* code works inside a function body — split
  the function and name the pieces instead
- Command dispatch: `map[string]func(...) error`, switch only for
  fallback/builtin cases
- Errors: `fmt.Errorf("...: %w", err)` for wrapping, sentinel `errors.New`
  for static conditions. Compare with `errors.Is/As`. Parse errors carry
  the upstream message so the CLI prints exactly what PHP prints
- Names describe the domain: `propertyName`, `parameterValues`,
  `foldedLine`; never `s`, `str`, `tmp`, `data` outside a 3-line scope
- Slices and maps are initialized, never nil, when they leave a function

## Testing

- stdlib `testing` only, table-driven with `t.Run` subtests and `t.Parallel`
- Golden tests: every case under `testdata/` is an input plus the frozen
  PHP output; a Go test runs the same command and compares byte for byte
- Pure logic gets unit tests next to the source (`fold.go` -> `fold_test.go`)

## Formatting

`make fmt` (gofmt + gofumpt + goimports via golangci-lint) before every
commit. CI/`make check` fails on unformatted code.
