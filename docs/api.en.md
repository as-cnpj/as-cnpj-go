# API

## Main package

`github.com/as-cnpj/as-cnpj-go`

## Unit functions

- `Normalize` and `NormalizeCNPJ`
- `IsValid` and `IsValidCNPJ`
- `Format` and `FormatCNPJ`
- `AssertValid` and `AssertValidCNPJ`
- `CalculateCheckDigits` and `CalculateCNPJCheckDigits`

## Options

`ValidationOptions`

- `DefaultOptions()`
- `Strict()`

## Batch

`ValidateMany` and `ValidateManyCNPJ` return `*BatchValidationResult`.

