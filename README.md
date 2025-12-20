# wellbras

Módulo em Golang, meus testes, treinos, funções experimentais, funções úteis, etc.

## Instalação

Para utilizar este módulo no seu projeto, podemos rodar o comando abaixo no terminal:

go get [github.com/tomgomes/wellbras](https://www.google.com/search?q=https://github.com/tomgomes/wellbras)

## Funcionalidades

### Busca Linear (Linear Search)

A função LinearSearch percorre uma slice (fatia) de inteiros para encontrar a posição de um valor específico.

```go
package main

import (
    "fmt"
    "github.com/tomgomes/wellbras"
)

func main() {
    lista := []int{10, 20, 30, 40}
    indice, encontrado := wellbras.LinearSearch(lista, 30)
    
    if encontrado {
        fmt.Printf("Encontrado no indice: %d\n", indice)
    }
}

```

## Como testar

Para garantir que tudo está funcionando corretamente, podemos rodar os testes unitários nativos do *Go*:

go test -v

## Licença

Este projeto está sob a licença *Apache 2.0*.

---
