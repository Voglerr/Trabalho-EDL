/*
	Converte um número inteiro para algarismos romanos

	Uso: go run main.go <numero>
*/
package main

import (
	"fmt"
	"os"
	"strconv"
)

// Conversao define uma relação entre um valor decimal e seu símbolo romano.
type Conversao struct {
	Valor   int
	Simbolo string
}

// NumeroParaRomano transforma um inteiro em uma string de algarismos romanos.
func NumeroParaRomano(numero int) string {
	// Se for zero ou negativo, retornamos vazio
	if numero <= 0 {
		return ""
	}

	// Tabela de conversão ordenada do maior para o menor.
	tabela := []Conversao{
		{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
		{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
		{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
	}

	resultado := ""

	for _, entrada := range tabela {
		// Enquanto o número for maior ou igual ao valor atual da tabela
		// Nesse for foi omitido a primeira parte que inicializa a variável e a última que atualiza
		// Equivalente a um while loop
		for numero >= entrada.Valor {
			resultado += entrada.Simbolo // Adiciona o símbolo romano
			numero -= entrada.Valor      // Subtrai o valor decimal correspondente
		}
	}

	return resultado
}

func main() {
	// Captura os argumentos da linha de comando
	argumentos := os.Args[1:]

	if len(argumentos) == 0 {
		fmt.Println("Uso: go run main.go <numero>")
		return
	}

	// Converte a entrada para inteiro
	numeroDecimal, erro := strconv.Atoi(argumentos[0])
	if erro != nil {
		fmt.Printf("Erro: '%s' não é um número válido.\n", argumentos[0])
		return
	}

	resultado := NumeroParaRomano(numeroDecimal)

	if resultado == "" {
		fmt.Println("Não é possível converter números menores ou iguais a zero.")
	} else {
		fmt.Printf("Decimal: %d | Romano: %s\n", numeroDecimal, resultado)
	}
}
