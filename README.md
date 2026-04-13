<div align="center">
  <img src="https://raw.githubusercontent.com/as-cnpj/as-cnpj-go/main/assets/brand/as-cnpj-logo-dark.svg" alt="AS-CNPJ Go" width="860" />
</div>

<p align="center">
  Biblioteca autoral AS-CNPJ para Go com validacao, normalizacao, formatacao, calculo de digitos verificadores e validacao em lote de CNPJ numerico e alfanumerico.
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go">Repositorio</a> |
  <a href="https://as-cnpj.org">Site</a> |
  <a href="https://github.com/as-cnpj/as-cnpj">Hub do ecossistema</a> |
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.md">API</a> |
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.md">Testes</a>
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go/actions/workflows/ci.yml"><img alt="CI as-cnpj-go" src="https://img.shields.io/github/actions/workflow/status/as-cnpj/as-cnpj-go/ci.yml?branch=main&style=flat-square&label=ci&labelColor=1C1917"></a>
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/LICENSE"><img alt="License MIT" src="https://img.shields.io/github/license/as-cnpj/as-cnpj-go?style=flat-square&label=license&labelColor=1C1917&color=84A870"></a>
  <a href="https://as-cnpj.org"><img alt="Site as-cnpj.org" src="https://img.shields.io/badge/as--cnpj.org-documentacao-FB923C?style=flat-square&labelColor=1C1917"></a>
</p>

Idiomas: **Portugues (Brasil)** | [English](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.en.md) | [Espanol](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.es.md) | [Francais](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.fr.md)

## Status

- repositorio publico e ativo;
- modulo Go publico e importavel pelo caminho do repositorio;
- API unitaria e validacao em lote ja implementadas;
- CI publica rodando em `Go 1.24`;
- zero dependencias externas alem da biblioteca padrao.

## Instalacao

```bash
go get github.com/as-cnpj/as-cnpj-go@latest
```

Import publico:

```go
import ascnpj "github.com/as-cnpj/as-cnpj-go"
```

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

## Casos de uso

- servicos Go que validam e normalizam documento antes de persistir;
- CLIs internas para saneamento e migracao de base;
- pipelines de integracao que precisam classificar entradas invalidas por motivo;
- suites de teste e homologacao com foco em throughput e previsibilidade.

## O que esta biblioteca entrega

- validacao de CNPJ numerico legado;
- validacao de CNPJ alfanumerico previsto pela Receita Federal para julho de 2026;
- suporte a entradas com mascara e sem mascara;
- modo permissivo e modo estrito;
- validacao em lote com `items` e `summary`;
- consistencia com os vetores compartilhados do ecossistema.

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

## Garantias centrais

- aceita `A-Z0-9` nos 12 primeiros caracteres;
- mantem os 2 digitos verificadores como numericos;
- usa modulo 11 com conversao `ASCII - 48`;
- normaliza entrada para caixa alta;
- rejeita ASCII nao imprimivel e repeticoes triviais invalidas;
- preserva ordem e motivo por item na validacao em lote.

## Documentacao e referencias

- [API da biblioteca](https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.md)
- [Estrategia de testes](https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.md)
- [Checklist de release](https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/release-checklist.md)
- [Politica de seguranca](https://github.com/as-cnpj/as-cnpj-go/blob/main/SECURITY.md)
- [Hub do ecossistema AS-CNPJ](https://github.com/as-cnpj/as-cnpj)

## Publicacao

- repositorio publicado: `as-cnpj-go`
- modulo publico: `github.com/as-cnpj/as-cnpj-go`
- distribuicao principal via caminho do modulo Go

## Vetores compartilhados

O `as-cnpj-go` nao define a verdade sozinho.

O contrato do ecossistema depende tambem de:

- vetores compartilhados no hub;
- regras documentadas a partir das fontes oficiais;
- convergencia entre implementacoes em linguagens diferentes.

## Manutencao

Maintainer: `@0moura`  
Contato institucional: `ascnpj@0moura.io`
