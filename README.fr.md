<div align="center">
  <img src="https://raw.githubusercontent.com/as-cnpj/as-cnpj-go/main/assets/brand/as-cnpj-logo-dark.svg" alt="AS-CNPJ Go" width="860" />
</div>

<p align="center">
  Bibliotheque auteur AS-CNPJ pour Go avec validation, normalisation, formatage, chiffres de controle et validation en lot du CNPJ numerique et alphanumerique.
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go">Depot</a> ·
  <a href="https://as-cnpj.org">Site</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj">Hub ecosysteme</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/docs/api.fr.md">API</a> ·
  <a href="https://github.com/as-cnpj/as-cnpj-go/blob/main/test/README.fr.md">Tests</a>
</p>

<p align="center">
  <a href="https://github.com/as-cnpj/as-cnpj-go/actions/workflows/ci.yml"><img alt="CI as-cnpj-go" src="https://img.shields.io/github/actions/workflow/status/as-cnpj/as-cnpj-go/ci.yml?branch=main&style=flat-square&label=ci&labelColor=1C1917"></a>
</p>

## Statut

- runtime Go publie dans un depot dedie ;
- algorithme valide avec `go test` ;
- aucune dependance externe hors bibliotheque standard ;
- contrat aligne sur les vecteurs partages du hub.

## API publique

- `Normalize`
- `IsValid`
- `Format`
- `AssertValid`
- `CalculateCheckDigits`
- `ValidateMany`

Aliases explicites :

- `NormalizeCNPJ`
- `IsValidCNPJ`
- `FormatCNPJ`
- `AssertValidCNPJ`
- `CalculateCNPJCheckDigits`
- `ValidateManyCNPJ`

## Commande de test

```powershell
go test ./...
```

## Documentation

- [API](docs/api.fr.md)
- [Decisions](docs/decisoes.fr.md)
- [Checklist de release](docs/release-checklist.fr.md)
- [Tests](test/README.fr.md)
