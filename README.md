<div align="center">
  <img src="https://raw.githubusercontent.com/as-cnpj/as-cnpj-go/main/assets/brand/as-cnpj-logo-dark.svg" alt="AS-CNPJ Go" width="860" />
</div>

<p align="center">
  Biblioteca autoral AS-CNPJ para Go com validacao, normalizacao, formatacao, calculo de digitos verificadores e validacao em lote de CNPJ numerico e alfanumerico.
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go">Repositorio</a> ·
  <a href="https://as-cnpj.org">Site</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj">Hub do ecossistema</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.md">API</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.md">Testes</a>
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go/actions/workflows/ci.yml"><img alt="CI as-cnpj-go" src="https://img.shields.io/github/actions/workflow/status/as-cnpj/as-cnpj-go/ci.yml?branch=main&style=flat-square&label=ci&labelColor=1C1917"></a>
</p>

## Status

- runtime Go publicado em repositorio dedicado;
- algoritmo validado com `go test`;
- sem dependencias externas alem da biblioteca padrao;
- contrato alinhado aos vetores compartilhados do hub.

## API publica

Funcoes principais:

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

## Exemplo rapido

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

## Validacao em lote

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

## Comando de teste

```powershell
go test ./...
```

## Documentacao

- [API](docs/api.md)
- [Decisoes](docs/decisoes.md)
- [Checklist de release](docs/release-checklist.md)
- [Testes](test/README.md)
