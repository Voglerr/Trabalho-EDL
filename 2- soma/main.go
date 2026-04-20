/*
	Printa a soma de todos os numeros que o usuario colocar na linha de comando

	Uso: go run main.go <numero1> <numero2> ... <numeroN>
*/
package main

import (
	"fmt"
	"os"	  // os consegue acessar os valores da linha de comando
	"strconv" // strconv permite converter texto em números
)

func main() {
	// os.Args[1:] contém todos os números da linha de comando num slice
	argumentos := os.Args[1:]

	// Verifica se o usuário passou algum número
	if len(argumentos) == 0 {
		fmt.Println("Uso: go run main.go <numero1> <numero2> ... <numeroN>")
		return
	}

	soma := 0.0

	// range itera sobre um slice e retorna o index e uma copia do elemento
	for _, valorTexto := range argumentos {
		// Tenta converter o texto para um número decimal (float64)
		numero, erro := strconv.ParseFloat(valorTexto, 64)

		if erro != nil {
			// Se o usuário digitou algo que não é número, pula para o próximo
			fmt.Printf("Aviso: '%s' não é um número válido e será ignorado.\n", valorTexto)
			continue
		}

		// Acumula o valor na variável soma
		soma += numero
	}

	// Exibe o resultado final
	fmt.Printf("------------------------------\n")
	fmt.Printf("A soma total é: %v\n", soma)
	fmt.Printf("------------------------------\n")
}
