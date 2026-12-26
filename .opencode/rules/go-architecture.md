# Go Architecture Rules (vobject)

Mandatory before touching any `.go` file. General Go knowledge lives in
`.agents/skills/cc-skills-golang/` — load the relevant skill; this file only
contains project-specific constraints.

## Repository shape

```
vobject-go/                  module github.com/lewenbraun/vobject
├── go.mod                   tool directives: golangci-lint, govulncheck, modernize
├── .golangci.yml            linters + formatters
├── Makefile                 build/install/test/vet/lint/fmt/vuln/modernize/check
├── cmd/vobject/             main.go — thin entry, no logic
├── testdata/                frozen reference outputs produced by the PHP original
└── internal/
    ├── app/                 CLI surface: argument parsing, command dispatch, logging, exit codes
    ├── ascii/               byte-wise ASCII case conversion (only A-Z/a-z change)
    ├── coerce/              string <-> number conversion with the reference's tolerant rules
    ├── mimedir/             text-format primitives: value/parameter escaping, line folding,
    │                        quoted-printable, strict base64, legacy character sets
    ├── names/               constants for property, parameter and component names
    ├── clock/               injectable "now" (tests and the reference run pin it)
    ├── uid/                 injectable UUID generator
    ├── datetime/            date, time, duration and vCard partial-date parsing
    ├── timezone/            TZID resolution: identifiers, Windows/Lotus/Exchange aliases, VTIMEZONE hints
    ├── wallclock/           date arithmetic on wall-clock fields with the reference's DST rules
    ├── recur/               recurrence rules, exception/override handling, calendar expansion
    ├── vobject/             the document model: Component, Property, Parameter, Document, Kind,
    │                        value codec interface, mimedir serialization, Problem/Options
    ├── validate/            validation and repair rules per component and document
    ├── value/               value codecs shared by both document families (text, binary, ...)
    │   ├── ical/            iCalendar-only codecs (date-time, duration, period, recur, ...)
    │   └── vcard/           vCard-only codecs (date-and-or-time, timestamp, ...)
    ├── schema/              VCALENDAR and VCARD registries: which component, property and
    │                        VALUE= names map to which codec; document factories
    └── parser/
        └── mimedir/         reader for the text format (unfolding, tokenizing, components)
```

Later parts add `internal/parser/json`, `internal/parser/xml`, `internal/writer/...`,
`internal/recur`, `internal/itip`, `internal/freebusy`, `internal/timezone`.

- **stdlib only** for runtime code. New dependencies require explicit user
  approval. Dev tools are NOT dependencies: they live in the go.mod `tool`
  block (`go get -tool ...`, run via `go tool <name>`)

## Dependency direction

`ascii`, `coerce`, `mimedir` depend on nothing inside the module. `vobject`
depends on them. `value/*` depends on `vobject`. `schema` depends on
`vobject` and `value/*`. `parser/*` depends on `schema`. `validate` depends on `schema` and `value/*`.
`app` depends on `parser/*`, `validate` and `vobject`. Never import upwards.

## Fidelity to the PHP original

- Every behaviour comes from `../upstream/vobject/lib`; mirror the PHP file
  structure in Go file names so a reviewer can find the counterpart
- PHP quirks are reproduced on purpose (byte-wise `strtoupper`, `(int)`
  casts, `precision=14` float printing, `"0"` being falsy). Document the
  quirk in the test, not in a code comment
- Anything non-deterministic in PHP (current time, random UIDs) goes through
  an injectable seam (`Clock`, `UIDSource`) so tests and the reference run
  are reproducible

## Extensibility seams

- Value codecs implement the `vobject.Codec` interface and are registered by
  name in `schema`; adding a value type never touches the model
- The CLI dispatches commands through a `map[string]func(...) error` in
  `internal/app`; each command lives in its own file
