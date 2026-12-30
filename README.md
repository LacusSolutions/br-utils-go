# BR Utils for Go

Brazilian document utilities (CPF and CNPJ) for Go, published as independent Go modules under the `go.lacus.solutions` vanity import path.

> **Status:** early pre-release scaffold (`0.0.1`). Every package currently exports a placeholder `HelloWorld()` function while the architecture and public APIs are defined.

## Packages

| Package | Go identifier | Module path | Description |
| ------- | ------------- | ----------- | ----------- |
| `br-utils-commons` | `brutilscommons` | `go.lacus.solutions/br-utils-commons` | Reusable utilities shared by the BR Utils packages |
| `cpf-dv` | `cpfdv` | `go.lacus.solutions/cpf-dv` | Utility to calculate check digits on CPF (Brazilian Individual Taxpayer ID) |
| `cpf-fmt` | `cpffmt` | `go.lacus.solutions/cpf-fmt` | Utility to format CPF (Brazilian Individual Taxpayer ID) |
| `cpf-gen` | `cpfgen` | `go.lacus.solutions/cpf-gen` | Utility to generate valid CPF (Brazilian Individual Taxpayer ID) |
| `cpf-val` | `cpfval` | `go.lacus.solutions/cpf-val` | Utility to validate CPF (Brazilian Individual Taxpayer ID) |
| `cpf-utils` | `cpfutils` | `go.lacus.solutions/cpf-utils` | Utilities to deal with CPF (Brazilian Individual Taxpayer ID) |
| `cnpj-dv` | `cnpjdv` | `go.lacus.solutions/cnpj-dv` | Utility to calculate check digits on CNPJ (Brazilian Business Tax ID) |
| `cnpj-fmt` | `cnpjfmt` | `go.lacus.solutions/cnpj-fmt` | Utility to format CNPJ (Brazilian Business Tax ID) |
| `cnpj-gen` | `cnpjgen` | `go.lacus.solutions/cnpj-gen` | Utility to generate valid CNPJ (Brazilian Business Tax ID) |
| `cnpj-val` | `cnpjval` | `go.lacus.solutions/cnpj-val` | Utility to validate CNPJ (Brazilian Business Tax ID) |
| `cnpj-utils` | `cnpjutils` | `go.lacus.solutions/cnpj-utils` | Utilities to deal with CNPJ (Brazilian Business Tax ID) |
| `br-utils` | `brutils` | `go.lacus.solutions/br-utils` | Utilities to deal with Brazilian documents (CPF and CNPJ) |

Each package is its own Go module in a top-level directory named after the module path suffix (`cnpj-dv/` is `module go.lacus.solutions/cnpj-dv`). Directory names keep the hyphenated package names, and Go package identifiers drop the hyphens: `cnpj-dv/` declares `package cnpjdv`. All modules start at the `0.0.1` pre-release version and are versioned and released independently.

The `go.lacus.solutions` domain serves the Go `go-import` meta tag that points this import path to the `LacusSolutions/br-utils-go` repository. Go resolves `go.lacus.solutions/<package>` to the matching top-level directory and tag `<package>/v<version>`.

Dependency direction follows the other BR Utils repositories:

```text
br-utils-commons → {cpf,cnpj}-dv, {cpf,cnpj}-fmt
{br-utils-commons, dv} → {cpf,cnpj}-{gen,val}
{cpf,cnpj}-{fmt,gen,val} → {cpf,cnpj}-utils
{cpf,cnpj}-utils → br-utils
```

## Usage

```bash
go get go.lacus.solutions/cnpj-dv@v0.0.1
```

```go
package main

import (
	"fmt"

	"go.lacus.solutions/cnpj-dv"
)

func main() {
	fmt.Println(cnpjdv.HelloWorld())
}
```

## Development

The monorepo targets Go 1.26 as the minimum supported version. Each top-level directory is an independent Go module with its own `go.mod` and `Version` constant. The root `go.work` file lists every module so commands run against the local checkout. Directory names keep the hyphens, while Go identifiers cannot, so `cnpj-dv/` is imported as `cnpjdv`.

```bash
go test go.lacus.solutions/...      # run all tests in the workspace
go test -race go.lacus.solutions/... # run all tests with the race detector
cd cnpj-dv && go test ./...         # run one module
go vet go.lacus.solutions/...       # run the standard linter
go build go.lacus.solutions/...     # compile all modules
gofmt -l .                          # list files that need formatting
```

Functions and constants are documented with standard Go doc comments, and `go doc go.lacus.solutions/cnpj-dv` renders them. When a package imports another module from this repository, add its `require` line (`go get go.lacus.solutions/<upstream>@v<version>`) to that package's `go.mod`; upstream modules must never import downstream ones. Do not add per-package copies of shared tooling configuration.

The CI workflow runs `gofmt`, `go mod tidy` verification per module, `go vet`, `go build`, and `go test -race` against the minimum supported Go version and the latest stable release.

## Releasing

Each package is tagged and released on its own. Tags follow `<package>/v<version>`, for example `cnpj-dv/v0.0.1`, so consumers can upgrade one package without touching the others.

Releases run manually through the `Release` GitHub Actions workflow (`.github/workflows/release.yml`). It reads the selected package's `Version` constant, verifies the module path and checks that `<package>/v<version>` does not already exist, runs the workspace checks, and creates the GitHub Release with its tag. Versions starting with `0.` or containing a suffix such as `-rc.1` are marked as pre-releases. The workflow uses the default `GITHUB_TOKEN` and needs no extra repository secrets.

To release a package, update its `Version` constant, commit the bump, push to `main`, and dispatch the workflow with the package selected. When packages start depending on each other, release upstream modules first so downstream `go.mod` requirements resolve against published tags.

## License

[MIT](LICENSE)
