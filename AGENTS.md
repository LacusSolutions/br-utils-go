# AGENTS.md

Orientation for AI agents working in the **BR Utils Go** repository (Go packages of BR Utils, available from GitHub).

## Status

Early pre-release scaffold (`0.0.1`). Every package exports only `Name`, `Version`, and a placeholder `HelloWorld()` function. The public APIs, architecture, and tooling are still being defined; do not treat the placeholder as a stable API.

## Layout

- `go.mod`: single Go module (`github.com/LacusSolutions/br-utils-go`, Go 1.26 minimum).
- `internal/version/version.go`: release version shared by every package and read by the release workflow.
- `packages/<pkg>/`: one Go package per product name. `br-utils-commons`, `cpf-*`, `cnpj-*`, `br-utils`.
- Directory names keep the hyphenated product names; Go package identifiers drop the hyphens (`cnpj-dv` is `package cnpjdv`, `br-utils-commons` is `package brutilscommons`).
- Source and tests live side by side: `packages/<pkg>/<pkg>.go` and `packages/<pkg>/<pkg>_test.go`.
- Each package mirrors the LICENSE at its root.

## Dependency direction

`br-utils-commons → {cpf,cnpj}-dv` and `br-utils-commons → {cpf,cnpj}-fmt`; `{br-utils-commons, dv} → {cpf,cnpj}-{gen,val}`; `{cpf,cnpj}-{fmt,gen,val} → {cpf,cnpj}-utils`; `{cpf,cnpj}-utils → br-utils`. Upstream packages must never import downstream ones. Check the sibling language repos in the workspace for domain semantics and parity expectations.

## Commands

Run from this repo root:

```bash
go test ./...
go test -race ./...
go test ./packages/<pkg>
go vet ./...
go build ./...
gofmt -l .
```

Do not add per-package build, lint, or format configuration; prefer the root module and the standard Go toolchain (`gofmt`, `go vet`, `go test`). Do not add dependencies without developer approval.

## Git and releases

- Conventional Commits with the package directory as scope, for example `feat(cpf-dv): ...`; use `internal` for root-only changes when no package scope fits.
- Work on `main` only when the developer asks for direct commits; otherwise use a feature branch and PR.
- Do not create tags or GitHub Releases, run the release workflow, or bump the version. Only the maintainer dispatches the release workflow.
- Version `0.0.1` is a pre-release placeholder. Never add `.cursor/`, `.claude/`, or other local tooling to the repository.
