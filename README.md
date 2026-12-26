# vobject-go

A Go port of **sabre/vobject 5.0.0** for working with calendar and contact data.
It reads, validates, repairs, and converts iCalendar (`.ics`) and vCard (`.vcf`)
files, expands recurring events, processes meeting invitations, and generates
free/busy reports.

The project currently provides a command-line program named `vobject`. Its
implementation packages live under `internal/`; it does not yet expose a public
Go library API for other modules to import.

## Features

- Read and write iCalendar and vCard text, including line folding, escaped
  values, legacy vCard 2.1 encodings, and a forgiving parsing mode.
- Validate documents and repair supported problems.
- Convert calendar data to and from jCal, and contacts to and from jCard
  (their JSON representations).
- Convert contacts between vCard 2.1, 3.0, and 4.0.
- Expand recurring events within a date range, including exceptions,
  rescheduled occurrences, time zones, and daylight-saving transitions.
- Split collections into separate calendar or contact documents and generate
  birthday calendars from contacts.
- Generate and process iTip scheduling messages: invitations, updates,
  cancellations, and attendee replies.
- Generate free/busy calendars, optionally using an availability calendar.

The application uses only the Go standard library and runs without PHP.
Development tools listed in `go.mod` have their own dependencies.

## Build

Requirements: **Go 1.27 or newer**. Named time zones require an available
IANA time zone database, normally supplied by the operating system or Go
installation. Git is needed for the clone command; Make is optional.

Clone the repository and build the executable:

```sh
git clone https://github.com/lewenbraun/vobject-go.git
cd vobject-go
go build -o vobject ./cmd/vobject
```

Alternatively, `make build` builds the same executable. `make install` builds
it and copies it to `~/.local/bin/vobject`.

## Usage

```text
vobject [options] command [arguments]
```

The examples below use `./vobject` from the repository directory. Replace the
sample filenames with your own calendar and contact files.

Validate a calendar or write a repaired copy:

```sh
./vobject validate calendar.ics
./vobject repair calendar.ics repaired.ics
```

Convert calendars and contacts between text and JSON, or upgrade a contact to
vCard 4.0:

```sh
./vobject --format=jcal --pretty convert calendar.ics calendar.json
./vobject --inputformat=json --format=mimedir convert calendar.json restored.ics
./vobject --format=jcard --pretty convert contact.vcf contact.json
./vobject --format=vcard40 convert old-contact.vcf contact.vcf
```

Expand recurring events or calculate busy periods within a date range. Date
boundaries below use `YYYYMMDD`; UTC date-times such as `20270101T000000Z` are
also accepted.

```sh
./vobject expand calendar.ics 20270101 20270201 > expanded.ics
./vobject --timezone=Europe/Berlin freebusy calendar.ics 20270101 20270201 > busy.ics
```

Split a collection or create a birthday calendar. `split` writes the resulting
documents consecutively to standard output; it does not create separate files.

```sh
./vobject split contacts.vcf > separated.vcf
./vobject birthdays contacts.vcf > birthdays.ics
```

Generate scheduling messages from an old and new calendar, or apply a received
message to an existing calendar. `--user` identifies the acting organizer or
attendee. Use the literal `none` for a missing calendar, such as the old calendar
when creating an invitation.

```sh
./vobject --user=mailto:organizer@example.com itip old.ics new.ics > messages.ics
./vobject itip-process invitation.ics existing.ics > updated.ics
```

### Commands

| Command | Arguments | Purpose |
| --- | --- | --- |
| `validate` | `input [output]` | Report document problems. |
| `repair` | `input [output]` | Repair supported problems and write the document. |
| `convert` | `input [output]` | Convert the document to the selected format. |
| `color` | `input [output]` | Display text with syntax colors. |
| `expand` | `input start end` | Expand recurring calendar events within a window. |
| `split` | `input [output]` | Write individual calendars or contacts from a collection. |
| `birthdays` | `input [output]` | Build a birthday calendar from contacts. |
| `itip` | `old new` | Generate scheduling messages; requires `--user`. |
| `itip-process` | `message [existing]` | Apply an invitation, update, cancellation, or reply. |
| `freebusy` | `input start end` | Generate a free/busy calendar. |

### Options and output

Options with values use `--name=value` syntax.

| Option | Purpose |
| --- | --- |
| `-h`, `--help` | Show the inherited help text. |
| `--format=FORMAT` | Select the output representation. |
| `--inputformat=FORMAT` | Override input format detection. |
| `--pretty` | Indent JSON output. |
| `--forgiving` | Accept some malformed text input. |
| `--timezone=ZONE` | Set the reference zone for expansion and free/busy generation; defaults to UTC. |
| `--user=ADDRESS` | Set the acting organizer or attendee for `itip`. |
| `--availability=FILE` | Supply an availability calendar for `freebusy`. |
| `-q` | Suppress banners and diagnostics; document data is still written. |

Accepted formats are `mimedir`, `icalendar`, `icalendar20`, `vcard`, `vcard21`,
`vcard30`, `vcard40`, `json`, `jcal`, and `jcard`. A `.json` filename selects
JSON automatically; other names default to calendar/contact text. XML formats
(xCal and xCard) are not implemented.

Where a command accepts `input [output]`, use `-` to read standard input or
write standard output. Omitting the output file writes document data to standard
output. Banners and diagnostics go to standard error and retain upstream color
escape sequences. Redirect document output with `>`; `-q` only silences
diagnostics.

## Compatibility and testing

The reference is **sabre/vobject 5.0.0**, upstream commit
`2533eb0d67b2030e4f2bdacac972beb556d50e0d`. The goal is to reproduce the behavior
of its command-line tool, including formatting and error behavior, rather than
recreate PHP's class structure. Additional commands expose recurrence,
collection, scheduling, and free/busy functionality.

Unit tests cover individual components. The command-line regression tests in
`internal/app/golden_test.go` compare output, diagnostics, and exit codes with
frozen results produced by the PHP original. Time-dependent and randomly
generated fields are normalized for relevant suites. Cases marked with `skip`
are excluded. Passing these tests establishes compatibility with those cases,
not every possible input or every upstream API.

Run all tests, including the checked-in regression fixtures:

```sh
go test ./...
```

Run static analysis, linting, tests, and a build together:

```sh
make check
```

The linter is pinned in `go.mod` and runs through `go tool golangci-lint`.
An initial check may download its dependencies. The PHP reference and fixture
generation tools are not required to run the included tests. The fixture set
contains many small files and may occupy considerably more disk space than its
combined file contents.

## Project layout

```text
cmd/vobject/    Program entry point
internal/       Parsing, document model, conversion, validation, dates,
                recurrence, scheduling, free/busy generation, and commands
testdata/       Input documents and frozen PHP reference outputs
```

## Upstream attribution

This project ports behavior from sabre/vobject and includes test data derived
from its test suite. The upstream copyright notice and BSD-3-Clause terms are
preserved in [LICENSE](LICENSE). The Go port is an independent project and does
not imply endorsement by Sabre or its contributors.
