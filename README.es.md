<div align="center">
  <img src="https://raw.githubusercontent.com/as-cnpj/as-cnpj-go/main/assets/brand/as-cnpj-logo-dark.svg" alt="AS-CNPJ Go" width="860" />
</div>

<p align="center">
  Biblioteca autoral AS-CNPJ para Go con validacion, normalizacion, formateo, calculo de digitos verificadores y validacion en lote de CNPJ numerico y alfanumerico.
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go">Repositorio</a> |
  <a href="https://as-cnpj.org">Sitio</a> |
  <a href="https://github.com/as-cnpj/as-cnpj">Hub del ecosistema</a> |
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.es.md">API</a> |
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.es.md">Pruebas</a>
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go/actions/workflows/ci.yml"><img alt="CI as-cnpj-go" src="https://img.shields.io/github/actions/workflow/status/as-cnpj/as-cnpj-go/ci.yml?branch=main&style=flat-square&label=ci&labelColor=1C1917"></a>
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/LICENSE"><img alt="License MIT" src="https://img.shields.io/github/license/as-cnpj/as-cnpj-go?style=flat-square&label=license&labelColor=1C1917&color=84A870"></a>
  <a href="https://as-cnpj.org"><img alt="Site as-cnpj.org" src="https://img.shields.io/badge/as--cnpj.org-documentacion-FB923C?style=flat-square&labelColor=1C1917"></a>
</p>

Idiomas: [Português (Brasil)](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.md) | [English](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.en.md) | **Español** | [Français](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.fr.md)

## Estado

- repositorio publico y activo;
- modulo Go publico e importable desde la ruta del repositorio;
- API unitaria y validacion en lote ya implementadas;
- CI publica ejecutandose en `Go 1.24`;
- cero dependencias externas mas alla de la biblioteca estandar.

## Instalacion

```bash
go get github.com/as-cnpj/as-cnpj-go@latest
```

Import publico:

```go
import ascnpj "github.com/as-cnpj/as-cnpj-go"
```

## Ejemplo rapido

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

## Validacion en lote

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

## Casos de uso

- servicios Go que validan y normalizan documentos antes de persistir;
- CLIs internas para saneamiento y migracion de bases;
- pipelines de integracion que necesitan clasificar entradas invalidas por motivo;
- suites de homologacion con foco en throughput y previsibilidad.

## Lo que entrega esta biblioteca

- validacion de CNPJ numerico legado;
- validacion de CNPJ alfanumerico previsto por la Receita Federal para julio de 2026;
- soporte para entradas con mascara y sin mascara;
- modo permisivo y modo estricto;
- validacion en lote con `items` y `summary`;
- consistencia con los vectores compartidos del ecosistema.

## API publica

Funciones principales:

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

## Garantias centrales

- acepta `A-Z0-9` en los primeros 12 caracteres;
- mantiene los 2 digitos verificadores numericos;
- usa modulo 11 con conversion `ASCII - 48`;
- normaliza la entrada a mayusculas;
- rechaza ASCII no imprimible y repeticiones triviales invalidas;
- preserva orden y motivo por item en la validacion en lote.

## Documentacion y referencias

- [API de la biblioteca](https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.es.md)
- [Estrategia de pruebas](https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.es.md)
- [Checklist de release](https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/release-checklist.es.md)
- [Politica de seguridad](https://github.com/as-cnpj/as-cnpj-go/blob/main/SECURITY.es.md)
- [Hub del ecosistema AS-CNPJ](https://github.com/as-cnpj/as-cnpj)

## Publicacion

- repositorio publicado: `as-cnpj-go`
- modulo publico: `github.com/as-cnpj/as-cnpj-go`
- distribucion principal por la ruta del modulo Go

## Vectores compartidos

`as-cnpj-go` no define la verdad por si solo.

El contrato del ecosistema tambien depende de:

- vectores compartidos en el hub;
- reglas documentadas a partir de fuentes oficiales;
- convergencia entre implementaciones en diferentes lenguajes.

## Mantenimiento

Maintainer: `@0moura`  
Contacto institucional: `ascnpj@0moura.io`
