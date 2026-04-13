<div align="center">
  <img src="https://raw.githubusercontent.com/as-cnpj/as-cnpj-go/main/assets/brand/as-cnpj-logo-dark.svg" alt="AS-CNPJ Go" width="860" />
</div>

<p align="center">
  Bibliotheque auteur AS-CNPJ pour Go avec validation, normalisation, formatage, calcul des chiffres de controle et validation en lot du CNPJ numerique et alphanumerique.
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go">Depot</a> |
  <a href="https://as-cnpj.org">Site</a> |
  <a href="https://github.com/as-cnpj/as-cnpj">Hub ecosysteme</a> |
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.fr.md">API</a> |
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.fr.md">Tests</a>
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go/actions/workflows/ci.yml"><img alt="CI as-cnpj-go" src="https://img.shields.io/github/actions/workflow/status/as-cnpj/as-cnpj-go/ci.yml?branch=main&style=flat-square&label=ci&labelColor=1C1917"></a>
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/LICENSE"><img alt="License MIT" src="https://img.shields.io/github/license/as-cnpj/as-cnpj-go?style=flat-square&label=license&labelColor=1C1917&color=84A870"></a>
  <a href="https://as-cnpj.org"><img alt="Site as-cnpj.org" src="https://img.shields.io/badge/as--cnpj.org-documentation-FB923C?style=flat-square&labelColor=1C1917"></a>
</p>

Langues: [Português (Brasil)](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.md) | [English](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.en.md) | [Español](https://github.com/as-cnpj/as-cnpj-go/blob/main/README.es.md) | **Français**

## Statut

- depot public et actif ;
- module Go public importable depuis le chemin du depot ;
- API unitaire et validation en lot deja implementees ;
- CI publique executee sur `Go 1.24` ;
- zero dependance externe au-dela de la bibliotheque standard.

## Installation

```bash
go get github.com/as-cnpj/as-cnpj-go@latest
```

Import public :

```go
import ascnpj "github.com/as-cnpj/as-cnpj-go"
```

## Exemple rapide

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

## Validation en lot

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

## Cas d'usage

- services Go qui valident et normalisent les documents avant persistance ;
- CLI internes pour nettoyage et migrations de base ;
- pipelines d'integration qui doivent classifier les entrees invalides par motif ;
- suites d'homologation avec focus sur le debit et la previsibilite.

## Ce que cette bibliotheque fournit

- validation du CNPJ numerique historique ;
- validation du CNPJ alphanumerique prevu par la Receita Federal pour juillet 2026 ;
- prise en charge des entrees masquees et non masquees ;
- mode permissif et mode strict ;
- validation en lot avec `items` et `summary` ;
- coherence avec les vecteurs partages de l'ecosysteme.

## API publique

Fonctions principales :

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

## Garanties centrales

- accepte `A-Z0-9` dans les 12 premiers caracteres ;
- conserve les 2 chiffres de controle numeriques ;
- utilise le module 11 avec conversion `ASCII - 48` ;
- normalise l'entree en majuscules ;
- rejette l'ASCII non imprimable et les repetitions triviales invalides ;
- preserve l'ordre et le motif par element dans la validation en lot.

## Documentation et references

- [API de la bibliotheque](https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.fr.md)
- [Strategie de tests](https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.fr.md)
- [Checklist de release](https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/release-checklist.fr.md)
- [Politique de securite](https://github.com/as-cnpj/as-cnpj-go/blob/main/SECURITY.fr.md)
- [Hub AS-CNPJ](https://github.com/as-cnpj/as-cnpj)

## Publication

- depot publie : `as-cnpj-go`
- module public : `github.com/as-cnpj/as-cnpj-go`
- distribution principale via le chemin du module Go

## Vecteurs partages

`as-cnpj-go` ne definit pas la verite a lui seul.

Le contrat de l'ecosysteme depend aussi de :

- vecteurs partages dans le hub ;
- regles documentees a partir des sources officielles ;
- convergence entre implementations dans des langages differents.

## Maintenance

Maintainer: `@0moura`  
Contact institutionnel: `ascnpj@0moura.io`
