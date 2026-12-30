# BR Utils for Go

Brazilian document utilities (CPF and CNPJ) for Go, available as a Go module directly from GitHub.

> **Status:** early pre-release scaffold (`0.0.1`). Every package currently exports a placeholder `HelloWorld()` function while the architecture and public APIs are defined.

## Packages

| Package | Go identifier | Description |
| ------- | ------------- | ----------- |
| `br-utils-commons` | `brutilscommons` | Reusable utilities shared by the BR Utils packages |
| `cpf-dv` | `cpfdv` | Utility to calculate check digits on CPF (Brazilian Individual Taxpayer ID) |
| `cpf-fmt` | `cpffmt` | Utility to format CPF (Brazilian Individual Taxpayer ID) |
| `cpf-gen` | `cpfgen` | Utility to generate valid CPF (Brazilian Individual Taxpayer ID) |
| `cpf-val` | `cpfval` | Utility to validate CPF (Brazilian Individual Taxpayer ID) |
| `cpf-utils` | `cpfutils` | Utilities to deal with CPF (Brazilian Individual Taxpayer ID) |
| `cnpj-dv` | `cnpjdv` | Utility to calculate check digits on CNPJ (Brazilian Business Tax ID) |
| `cnpj-fmt` | `cnpjfmt` | Utility to format CNPJ (Brazilian Business Tax ID) |
| `cnpj-gen` | `cnpjgen` | Utility to generate valid CNPJ (Brazilian Business Tax ID) |
| `cnpj-val` | `cnpjval` | Utility to validate CNPJ (Brazilian Business Tax ID) |
| `cnpj-utils` | `cnpjutils` | Utilities to deal with CNPJ (Brazilian Business Tax ID) |
| `br-utils` | `brutils` | Utilities to deal with Brazilian documents (CPF and CNPJ) |

All packages share the `0.0.1` pre-release version and live under `packages/<package>/` in a single Go module, `github.com/LacusSolutions/br-utils-go`. Directory names keep the hyphenated package names, and Go package identifiers drop the hyphens: `packages/cnpj-dv` declares `package cnpjdv`.

Dependency direction follows the other BR Utils repositories:

```text
br-utils-commons → {cpf,cnpj}-dv, {cpf,cnpj}-fmt
{br-utils-commons, dv} → {cpf,cnpj}-{gen,val}
{cpf,cnpj}-{fmt,gen,val} → {cpf,cnpj}-utils
{cpf,cnpj}-utils → br-utils
```

## Usage

```bash
go get github.com/LacusSolutions/br-utils-go/packages/cnpj-dv@v0.0.1
```

```go
package main

import (
	"fmt"

	"github.com/LacusSolutions/br-utils-go/packages/cnpj-dv"
)

func main() {
	fmt.Println(cnpjdv.HelloWorld())
}
```

## Development

The monorepo uses the standard Go toolchain with Go 1.26 as the minimum supported version. The module definition lives in the root `go.mod`; the shared version string lives in `internal/version/version.go`; each package lives under `packages/<package>/` with its tests in the same directory.

```bash
go test ./...                       # run all tests
go test -race ./...                 # run all tests with the race detector
go test ./packages/cnpj-dv          # run one package
go vet ./...                        # run the standard linter
go build ./...                      # compile all packages
gofmt -l .                          # list files that need formatting
```

The `packages` directory mirrors the other language repositories. Directory names keep the hyphens, while Go identifiers cannot, so `packages/cpf-dv` is imported as `cpfdv`. Functions and constants are documented with standard Go doc comments, and `go doc github.com/LacusSolutions/br-utils-go/packages/cnpj-dv` renders them. Do not add per-package copies of shared configuration.

The CI workflow runs `gofmt`, `go mod tidy` verification, `go vet`, `go build`, and `go test -race` against the minimum supported Go version and the latest stable release.

## Releasing

Go modules are distributed directly from GitHub, so there is no registry publish step. Once a `v<version>` tag exists, `go get github.com/LacusSolutions/br-utils-go/packages/cnpj-dv@v<version>` resolves that revision.

Releases run manually through the `Release` GitHub Actions workflow (`.github/workflows/release.yml`). It reads the version from `internal/version/version.go`, refuses to continue if the matching tag already exists, runs the checks, and creates the GitHub Release with its tag. Versions starting with `0.` or containing a suffix such as `-rc.1` are marked as pre-releases. The workflow uses the default `GITHUB_TOKEN` and needs no extra repository secrets.

To release a new version, update `Version` in `internal/version/version.go`, commit the bump, and dispatch the workflow from `main`.

## License

[MIT](LICENSE)
