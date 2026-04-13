<div align="center">
  <img src="https://raw.githubusercontent.com/as-cnpj/as-cnpj-go/main/assets/brand/as-cnpj-logo-dark.svg" alt="AS-CNPJ Go" width="860" />
</div>

<p align="center">
  Author-led AS-CNPJ library for Go with validation, normalization, formatting, check digit calculation, and batch validation for numeric and alphanumeric CNPJ.
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go">Repository</a> |
  <a href="https://as-cnpj.org">Site</a> |
  <a href="https://github.com/as-cnpj/as-cnpj">Ecosystem hub</a> |
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.en.md">API</a> |
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.en.md">Tests</a>
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go/actions/workflows/ci.yml"><img alt="CI as-cnpj-go" src="https://img.shields.io/github/actions/workflow/status/as-cnpj/as-cnpj-go/ci.yml?branch=main&style=flat-square&label=ci&labelColor=1C1917"></a>
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/LICENSE"><img alt="License MIT" src="https://img.shields.io/github/license/as-cnpj/as-cnpj-go?style=flat-square&label=license&labelColor=1C1917&color=84A870"></a>
  <a href="https://as-cnpj.org"><img alt="Site as-cnpj.org" src="https://img.shields.io/badge/as--cnpj.org-documentation-FB923C?style=flat-square&labelColor=1C1917"></a>
</p>

Languages: [Português (Brasil)](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.md) | **English** | [Español](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.es.md) | [Français](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.fr.md)

## Status

- public and active repository;
- public Go module importable from the repository path;
- unit API and batch validation already implemented;
- public CI running on `Go 1.24`;
- zero external dependencies beyond the standard library.

## Installation

```bash
go get github.com/as-cnpj/as-cnpj-go@latest
```

Public import:

```go
import ascnpj "github.com/as-cnpj/as-cnpj-go"
```

## Quick example

```go
package main

import (
    "fmt"

    ascnpj "github.com/as-cnpj/as-cnpj-go"
)

func main() {
    valid := ascnpj.IsValid("12.ABC.345/01DE-35")
    normalized, _ := ascnpj.Normalize("12.abc.345/01de-35")
    formatted := ascnpj.Format("12ABC34501DE35")
    asserted, _ := ascnpj.AssertValid("12.ABC.345/01DE-35", ascnpj.Strict())
    dv, _ := ascnpj.CalculateCNPJCheckDigits("12ABC34501DE")

    fmt.Println(valid, normalized, *formatted, asserted, dv)
}
```

## Batch validation

```go
result, _ := ascnpj.ValidateMany([]any{
    "12.ABC.345/01DE-35",
    "12.ABC.345/01DE-36",
    nil,
})

fmt.Println(result.Items[0].Valid)
fmt.Println(result.Items[1].Reason)
fmt.Println(result.Summary.Reasons)
```

## Use cases

- Go services that validate and normalize documents before persistence;
- internal CLIs for cleanup and migration flows;
- integration pipelines that need grouped invalid reasons;
- homologation suites focused on throughput and predictability.

## What this library provides

- validation for legacy numeric CNPJ;
- validation for alphanumeric CNPJ expected by Receita Federal in July 2026;
- support for masked and unmasked input;
- permissive mode and strict mode;
- batch validation with `items` and `summary`;
- consistency with the shared vectors of the ecosystem.

## Public API

Main functions:

- `Normalize(value string) (string, error)`
- `NormalizeCNPJ(value string) (string, error)`
- `IsValid(value string, options ...ValidationOptions) bool`
- `IsValidCNPJ(value string, options ...ValidationOptions) bool`
- `Format(value string, options ...ValidationOptions) *string`
- `FormatCNPJ(value string, options ...ValidationOptions) *string`
- `AssertValid(value string, options ...ValidationOptions) (string, error)`
- `AssertValidCNPJ(value string, options ...ValidationOptions) (string, error)`
- `CalculateCheckDigits(base12 string) (string, error)`
- `CalculateCNPJCheckDigits(base12 string) (string, error)`
- `ValidateMany(values []any, options ...ValidationOptions) (*BatchValidationResult, error)`
- `ValidateManyCNPJ(values []any, options ...ValidationOptions) (*BatchValidationResult, error)`

## Core guarantees

- accepts `A-Z0-9` in the first 12 characters;
- keeps the 2 check digits numeric;
- uses modulo 11 with `ASCII - 48` conversion;
- normalizes input to uppercase;
- rejects non-printable ASCII and trivial invalid repetition;
- preserves order and reason per item in batch validation.

## Documentation and references

- [Library API](https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.en.md)
- [Testing strategy](https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.en.md)
- [Release checklist](https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/release-checklist.en.md)
- [Security policy](https://github.com/as-cnpj/as-cnpj-go/blob/main/SECURITY.en.md)
- [AS-CNPJ ecosystem hub](https://github.com/as-cnpj/as-cnpj)

## Publication

- published repository: `as-cnpj-go`
- public module: `github.com/as-cnpj/as-cnpj-go`
- primary distribution through the Go module path

## Shared vectors

`as-cnpj-go` does not define the truth alone.

The ecosystem contract also depends on:

- shared vectors in the hub;
- rules documented from official sources;
- convergence across implementations in different languages.

## Maintenance

Maintainer: `@0moura`  
Institutional contact: `ascnpj@0moura.io`
