<div align="center">
  <img src="https://raw.githubusercontent.com/as-cnpj/as-cnpj-go/main/assets/brand/as-cnpj-logo-dark.svg" alt="AS-CNPJ Go" width="860" />
</div>

<p align="center">
  Biblioteca autoral AS-CNPJ para Go con validacion, normalizacion, formateo, digitos verificadores y validacion en lote de CNPJ numerico y alfanumerico.
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go">Repositorio</a> ·
  <a href="https://as-cnpj.org">Sitio</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj">Hub del ecosistema</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.es.md">API</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.es.md">Pruebas</a>
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go/actions/workflows/ci.yml"><img alt="CI as-cnpj-go" src="https://img.shields.io/github/actions/workflow/status/as-cnpj/as-cnpj-go/ci.yml?branch=main&style=flat-square&label=ci&labelColor=1C1917"></a>
</p>

## Estado

- runtime Go publicado en un repositorio dedicado;
- algoritmo validado con `go test`;
- sin dependencias externas aparte de la biblioteca estandar;
- contrato alineado con los vectores compartidos del hub.

## API publica

- `Normalize`
- `IsValid`
- `Format`
- `AssertValid`
- `CalculateCheckDigits`
- `ValidateMany`

Aliases explicitos:

- `NormalizeCNPJ`
- `IsValidCNPJ`
- `FormatCNPJ`
- `AssertValidCNPJ`
- `CalculateCNPJCheckDigits`
- `ValidateManyCNPJ`

## Comando de prueba

```powershell
go test ./...
```

## Documentacion

- [API](docs/api.es.md)
- [Decisiones](docs/decisoes.es.md)
- [Checklist de release](docs/release-checklist.es.md)
- [Pruebas](test/README.es.md)
