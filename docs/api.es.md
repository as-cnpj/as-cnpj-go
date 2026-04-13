# API

## Paquete principal

`github.com/as-cnpj/as-cnpj-go`

## Funciones unitarias

- `Normalize` y `NormalizeCNPJ`
- `IsValid` y `IsValidCNPJ`
- `Format` y `FormatCNPJ`
- `AssertValid` y `AssertValidCNPJ`
- `CalculateCheckDigits` y `CalculateCNPJCheckDigits`

## Opciones

`ValidationOptions`

- `DefaultOptions()`
- `Strict()`

## Batch

`ValidateMany` y `ValidateManyCNPJ` retornan `*BatchValidationResult`.

