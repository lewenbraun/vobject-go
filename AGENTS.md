# vobject — agent instructions

Agents read this file before doing work in this repository. These instructions
are mandatory.

## What this project is

A Go port of the PHP library sabre/vobject 5.0.0 (iCalendar and vCard
parsing, serialization, validation, recurrence expansion, iTip scheduling,
free/busy generation). The PHP original lives in `../upstream/vobject` and is
the reference for every behaviour: when in doubt, read the PHP source and
reproduce it, including its quirks. The binary `vobject` mirrors the upstream
CLI (`bin/vobject`) command for command.

## Mandatory language-specific rules

Code rules live in `.opencode/rules/`. They are mandatory and not ranked.
Before editing any `.go` file, read both in full:

- @.opencode/rules/go-architecture.md
- @.opencode/rules/go-code-rules.md

## Skills

Community Go skills (samber/cc-skills-golang) are installed in
`.agents/skills/cc-skills-golang/skills/`. Recommended combos:

- **Writing/editing Go code**: golang-code-style + golang-naming +
  golang-error-handling + golang-safety
- **CLI work**: golang-cli + golang-project-layout
- **Testing**: golang-testing
- **Before commit**: golang-lint (config is .golangci.yml) +
  golang-modernize (`go tool modernize ./...`)

Project constraints override skills: stdlib-only, no new deps without
explicit user approval.

## Behavioural discipline

- Answer every explicit request in the user's message
- "в чат / in chat / на аппрув" means output text in chat. Do not create or
  edit files unless the user explicitly says to write into the project
- After finishing, re-scan the latest user message and verify nothing was
  skipped
- Run `make check` after any code change; report linter output verbatim
- Write all documentation and code identifiers in English; talk to the user
  in Russian

## Explaining technical terms

The user does not know the domain jargon. Every term beyond absolute basics
(file, folder, program, variable) is explained in plain language in the same
sentence where it first appears, in every answer, even if it was explained
before. An answer where the user has to google a term is a failed answer.

## Project essentials

- Module `github.com/lewenbraun/vobject`, Go 1.27, stdlib only
- Binary `vobject`: `cmd/vobject/main.go` is a thin entry; all logic lives in
  `internal/`
- Reference outputs are produced by the PHP original through the scripts in
  `../tools/`; the Go tests compare against those frozen outputs in
  `testdata/`
- Tooling pinned in the go.mod `tool` block: golangci-lint, govulncheck,
  modernize. Run via `go tool <name>` or make targets
