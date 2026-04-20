/*
	Printa uma sequência de números Fibonacci de tamanho n, sendo n um número que o usuário envia durante a execução do programa
*/

// package é uma forma de agrupar funções e é feito de todos os arquivos no diretório
package main

// fmt permite usar funções de input e output
import "fmt"

// função que retorna a sequência fibonacci 
func fibonacci(n int) []int {
	if n <= 0 {
		// retorna um slice vazio
		return []int{}
	}
	
	// cria um slice, uma array com tamanho dinâmico, que tem capacidade n
	sequencia := make([]int, 0, n)
	
	// inicializa os primeiros valores com inferência de tipo
	a, b := 0, 1

	// Go só tem for para construir loops, e diferente de C ou Java não precisa de parênteses
	for i := 0; i < n; i++ {
		// Adiciona o próximo elemento da sequência
		sequencia = append(sequencia, a)
		// atualização de variáveis parecidas com python (a+b executa primeiro, depois os valores são salvos nas variáveis)
		a, b = b, a+b
	}
	
	// Funções podem retornar arrays e slices em Go
	return sequencia
}

func main() {
	// Declarando um inteiro n
	var n int

	fmt.Print("Digite a quantidade de números da sequência: ")

	// Scanln lê uma linha e guarda valores separados por espaço. 
	// Termina de ler quando vê um newline, ou quando detecta um primeiro caractere inválido. 
	// Retorna a quantidade de argumentos lidos e se houve um erro (nil se não aconteceram erros)
	_, err := fmt.Scanln(&n)
	if err != nil {
		fmt.Println("Erro: Por favor, insira um número inteiro válido.")

		// Lê os caracteres restantes que não foram lidos no primeiro Scanln
		var descartar string
		fmt.Scanln(&descartar)

		return
	}

	// Guarda o slice com inferência de tipo
	resultado := fibonacci(n)

	fmt.Printf("Sequência de Fibonacci (%d termos): %v\n", n, resultado)
}
