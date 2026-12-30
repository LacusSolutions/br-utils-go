# AGENTS.md

Orientation for AI agents working in the **BR Utils Go** repository (Go modules of BR Utils, published under `go.lacus.solutions`).

## Status

Early pre-release scaffold (`0.0.1`). Every package exports only `Name`, `Version`, and a placeholder `HelloWorld()` function. The public APIs, architecture, and tooling are still being defined; do not treat the placeholder as a stable API.

## Layout

- Top-level directories are independent Go modules: `br-utils-commons`, `cpf-*`, `cnpj-*`, `br-utils`.
- Each module path is `go.lacus.solutions/<dir>`; the directory name must match the module path suffix so the `go.lacus.solutions` vanity import path resolves to it.
- Directory names keep the hyphenated product names; Go package identifiers drop the hyphens (`cnpj-dv` is `package cnpjdv`, `br-utils-commons` is `package brutilscommons`).
- Each module has its own `go.mod`, a `Version` constant, and a LICENSE mirror, with source and tests side by side: `<pkg>/<ident>.go` and `<pkg>/<ident>_test.go`.
- The root `go.work` lists every module for local development. Keep its `use` entries in sync when adding or removing a module.

## Dependency direction

`br-utils-commons → {cpf,cnpj}-dv` and `br-utils-commons → {cpf,cnpj}-fmt`; `{br-utils-commons, dv} → {cpf,cnpj}-{gen,val}`; `{cpf,cnpj}-{fmt,gen,val} → {cpf,cnpj}-utils`; `{cpf,cnpj}-utils → br-utils`. Upstream packages must never import downstream ones. When a module imports another BR Utils module, add a versioned `require go.lacus.solutions/<upstream> v<version>` entry to its `go.mod`. Check the sibling language repos in the workspace for domain semantics and parity expectations.

## Commands

Run from this repo root:

```bash
go test go.lacus.solutions/...
go test -race go.lacus.solutions/...
cd <pkg> && go test ./...
go vet go.lacus.solutions/...
go build go.lacus.solutions/...
gofmt -l .
```

Do not add per-package build, lint, or format configuration; prefer the root `go.work`, each module's `go.mod`, and the standard Go toolchain (`gofmt`, `go vet`, `go test`). Do not add dependencies without developer approval.

## Git and releases

- Conventional Commits with the package directory as scope, for example `feat(cpf-dv): ...`; use `internal` for root-only changes when no package scope fits.
- Work on `main` only when the developer asks for direct commits; otherwise use a feature branch and PR.
- Do not create tags or GitHub Releases, run the release workflow, or bump versions. Only the maintainer dispatches the release workflow, one package at a time.
- Release tags follow `<pkg>/v<version>`. Release upstream modules before modules that depend on them.
- Version `0.0.1` per module is a pre-release placeholder. Never add `.cursor/`, `.claude/`, or other local tooling to the repository.
