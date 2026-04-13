# Decisoes

## Biblioteca padrao apenas

Esta biblioteca usa apenas a biblioteca padrao de Go.

## Go 1.24.2

Go 1.24.2 foi adotado como baseline inicial.

## Sem dependencias externas

O nucleo e os testes nao dependem de bibliotecas terceiras.

## Batch com structs simples

`ValidationItem`, `BatchSummary` e `BatchValidationResult` usam structs simples para manter retorno previsivel e serializavel.
