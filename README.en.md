<div align="center">
  <img src="https://raw.githubusercontent.com/as-cnpj/as-cnpj-go/main/assets/brand/as-cnpj-logo-dark.svg" alt="AS-CNPJ Go" width="860" />
</div>

<p align="center">
  Author-led AS-CNPJ library for Go with validation, normalization, formatting, check digits, and batch validation for numeric and alphanumeric CNPJ.
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go">Repository</a> ·
  <a href="https://as-cnpj.org">Site</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj">Ecosystem hub</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.en.md">API</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.en.md">Tests</a>
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go/actions/workflows/ci.yml"><img alt="CI as-cnpj-go" src="https://img.shields.io/github/actions/workflow/status/as-cnpj/as-cnpj-go/ci.yml?branch=main&style=flat-square&label=ci&labelColor=1C1917"></a>
</p>

## Status

- Go runtime published in a dedicated repository;
- algorithm validated with `go test`;
- no external dependencies beyond the standard library;
- contract aligned with the shared vectors from the hub.

## Public API

- `Normalize`
- `IsValid`
- `Format`
- `AssertValid`
- `CalculateCheckDigits`
- `ValidateMany`

Explicit aliases:

- `NormalizeCNPJ`
- `IsValidCNPJ`
- `FormatCNPJ`
- `AssertValidCNPJ`
- `CalculateCNPJCheckDigits`
- `ValidateManyCNPJ`

## Test command

```powershell
go test ./...
```

## Documentation

- [API](docs/api.en.md)
- [Decisions](docs/decisoes.en.md)
- [Release checklist](docs/release-checklist.en.md)
- [Tests](test/README.en.md)
