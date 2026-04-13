# API

## Pacote principal

`github.com/as-cnpj/as-cnpj-go`

## Funcoes unitarias

- `Normalize` e `NormalizeCNPJ`
- `IsValid` e `IsValidCNPJ`
- `Format` e `FormatCNPJ`
- `AssertValid` e `AssertValidCNPJ`
- `CalculateCheckDigits` e `CalculateCNPJCheckDigits`

## Opcoes

`ValidationOptions`

- `DefaultOptions()`
- `Strict()`

## Batch

`ValidateMany` e `ValidateManyCNPJ` retornam `*BatchValidationResult`.

Cada item contem:

- `Index`
- `Input`
- `Normalized`
- `Formatted`
- `Valid`
- `StrictValid`
- `Reason`

O resumo contem:

- `Total`
- `Valid`
- `Invalid`
- `Reasons`

