// Arquivo principal do programa (entrypoint) 🫡
// Convenção de mercado: colocar em cmd/<nome-app>/main.go
package main

// Importa os pacotes necessários
import (
	"bufio"
	"fmt"
	"os"
	"strings"

	// "github.com/seu-usuario/meu-projeto-go/internal/fibonacci"
	// "github.com/seu-usuario/meu-projeto-go/internal/hello"
	"meu-projeto-go/internal/fibonacci"
	"meu-projeto-go/internal/hello"
)

// Função principal do programa
func main() {
	// Mensagem inicial da aplicação
	fmt.Println("🚀 Meu primeiro projeto em Go com estrutura de mercado!")

	// Chamada para função de saudação
	hello.SayHello()

	// Demonstração: cálculo do 10º número de Fibonacci
	n := 10
	// Chama a função Fibonacci do pacote fibonacci
	// fibonacci // importado acima
	// Fibonacci(n) // retorna o n-ésimo número da sequência
	// := é usado para declarar e inicializar a variável
	valor := fibonacci.Fibonacci(n)
	// Imprime o resultado com formatação
	fmt.Printf("F(%d) = %d\n", n, valor)

	// Demonstração: imprimir a sequência completa até n
	fibonacci.PrintSequence(n)

	fmt.Println("--------------------------")

	// ===== DEMONSTRAÇÃO PASSO A PASSO PARA A AULA =====

	fmt.Println("=== ESTRUTURAS DE CONTROLE, ARRAYS, MAPS E STRUCTS ===")
	fmt.Println()

	// PASSO 1: IF/ELSE - Condicionais
	fmt.Println("📋 PASSO 1: IF/ELSE")
	idade := 17
	fmt.Printf("Verificando idade: %d anos\n", idade)

	if idade >= 18 {
		fmt.Println("✅ Maior de idade - pode dirigir!")
	} else {
		fmt.Println("❌ Menor de idade - não pode dirigir ainda")
	}
	fmt.Println()

	// PASSO 2: ARRAYS - Coleções de tamanho fixo
	fmt.Println("📋 PASSO 2: ARRAYS")

	// Array de tamanho fixo [5]
	var notas [5]float64
	notas[0] = 8.5
	notas[1] = 7.2
	notas[2] = 9.1
	notas[3] = 6.8
	notas[4] = 8.9

	fmt.Printf("Notas do aluno: %v\n", notas)
	fmt.Printf("Primeira nota: %.1f\n", notas[0])
	fmt.Printf("Última nota: %.1f\n", notas[4])
	fmt.Println()

	// PASSO 3: MAPS - Chave-valor (como dicionários)
	fmt.Println("📋 PASSO 3: MAPS")

	// Map de string para int
	pontuacao := make(map[string]int)
	pontuacao["João"] = 85
	pontuacao["Maria"] = 92
	pontuacao["Pedro"] = 78

	fmt.Printf("Pontuações: %v\n", pontuacao)
	fmt.Printf("Pontuação da Maria: %d\n", pontuacao["Maria"])
	fmt.Println()

	// PASSO 4: STRUCTS - Estruturas personalizadas
	fmt.Println("📋 PASSO 4: STRUCTS")

	// Definindo uma struct inline (normalmente seria definida fora da main)
	type Aluno struct {
		Nome  string
		Nota  float64
		Turma string
	}

	// Criando um aluno
	aluno1 := Aluno{
		Nome:  "Carlos",
		Nota:  8.5,
		Turma: "A",
	}

	fmt.Printf("Aluno: %+v\n", aluno1)
	fmt.Printf("Nome: %s, Nota: %.1f, Turma: %s\n",
		aluno1.Nome, aluno1.Nota, aluno1.Turma)
	fmt.Println()

	// PASSO 5: SWITCH CASE - Menu de opções
	fmt.Println("📋 PASSO 5: SWITCH CASE")

	// Vamos simular diferentes opções
	opcoes := []string{"segunda", "terca", "quarta", "quinta", "sexta"}

	for _, dia := range opcoes {
		fmt.Printf("Dia: %s - ", dia)

		switch dia {
		case "segunda":
			fmt.Println("Início da semana! 💪")
		case "terca", "quarta", "quinta":
			fmt.Println("Meio da semana... 😐")
		case "sexta":
			fmt.Println("SEXTOU! 🎉")
		default:
			fmt.Println("Fim de semana! 😴")
		}
	}
	fmt.Println()

	// PASSO 6: TIPOS DE LAÇOS FOR
	fmt.Println("📋 PASSO 6: TIPOS DE LAÇOS FOR")

	// 6.1 For básico (contador)
	fmt.Println("6.1 - For básico (contador):")
	for i := 1; i <= 3; i++ {
		fmt.Printf("  Contagem: %d\n", i)
	}

	// 6.2 For como while
	fmt.Println("6.2 - For como while:")
	numero := 1
	for numero <= 3 {
		fmt.Printf("  Número: %d\n", numero)
		numero++
	}

	// 6.3 For range com array/slice
	fmt.Println("6.3 - For range com array:")
	frutas := []string{"maçã", "banana", "laranja"}
	for i, fruta := range frutas {
		fmt.Printf("  %d: %s\n", i, fruta)
	}

	// 6.4 For range com map
	fmt.Println("6.4 - For range com map:")
	for nome, pontos := range pontuacao {
		status := "Reprovado"
		if pontos >= 80 {
			status = "Aprovado"
		}
		fmt.Printf("  %s: %d pontos - %s\n", nome, pontos, status)
	}

	// 6.5 For range com slice de structs
	fmt.Println("6.5 - For range com structs:")
	turma := []Aluno{
		{Nome: "Ana", Nota: 9.0, Turma: "A"},
		{Nome: "Bruno", Nota: 7.5, Turma: "B"},
		{Nome: "Clara", Nota: 8.8, Turma: "A"},
	}

	for i, aluno := range turma {
		conceito := "C"
		if aluno.Nota >= 9.0 {
			conceito = "A"
		} else if aluno.Nota >= 8.0 {
			conceito = "B"
		}
		fmt.Printf("  %d: %s (Turma %s) - Nota: %.1f - Conceito: %s\n",
			i+1, aluno.Nome, aluno.Turma, aluno.Nota, conceito)
	}

	fmt.Println()
	fmt.Println("🎯 FIM DA DEMONSTRAÇÃO!")
	fmt.Println("Todos os conceitos foram demonstrados: IF/ELSE, ARRAYS, MAPS, STRUCTS, SWITCH e FOR!")

	fmt.Println("---------switch meus dados------------")
	// MEU SWITCH
	meuNome := "Keven Costa"
	minhaIdade := 28
	meuGenero := "Masculino"

	// informações do menu
	fmt.Println("--- Minhas Informações ---")
	fmt.Println("O q vc quer saber sobre mim?")
	fmt.Println("(Digite: nome, idade oou genero)")

	// ler entrada
	reader := bufio.NewReader(os.Stdin)

	// aq eu digito
	fmt.Print("Digite a opção: ")
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Erro ao ler a entrada:", err)
		return
	}

	// 5. Limpa a entrada (remove o "Enter" e espaços)
	opcao := strings.TrimSpace(input)

	// verificando
	switch opcao {
	case "nome":
		fmt.Printf("Meu nome é: %s\n", meuNome)
	case "idade":
		fmt.Printf("Minha idade é: %d anos\n", minhaIdade)
	case "genero":
		fmt.Printf("Meu gênero é: %s\n", meuGenero)
	default:
		// se nao digitar as opções
		fmt.Printf("Desculpe, não tenho a informação '%s'. Tente 'nome', 'idade' ou 'genero'.\n", opcao)
	}
}
