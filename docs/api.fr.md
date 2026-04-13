# API

## Package principal

`github.com/as-cnpj/as-cnpj-go`

## Fonctions unitaires

- `Normalize` et `NormalizeCNPJ`
- `IsValid` et `IsValidCNPJ`
- `Format` et `FormatCNPJ`
- `AssertValid` et `AssertValidCNPJ`
- `CalculateCheckDigits` et `CalculateCNPJCheckDigits`

## Options

`ValidationOptions`

- `DefaultOptions()`
- `Strict()`

## Batch

`ValidateMany` et `ValidateManyCNPJ` retournent `*BatchValidationResult`.

