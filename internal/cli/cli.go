// Package cli implementa a interface de linha de comando do ARA 310.
package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/allyxzs/ara310/internal/agent"
	"github.com/allyxzs/ara310/internal/web"
)

const banner = `
   ___    ____  ___       ____   ___   ___
  /   |  / __ \/   |     |___ \ / _ \ / _ \
 / /| | / /_/ / /| |      __) | | | | | | |
/ ___ |/ _, _/ ___ |     / __/ | |_| | |_| |
/_/  |_/_/ |_/_/  |_|    |_____| \___/ \___/
       geometria computacional 2D em Go
`

var examples = []string{
	"distancia de (0,0) a (3,4)",
	"area do triangulo (0,0) (4,0) (0,3)",
	"hull de (0,0) (1,1) (2,0) (1,2)",
	"ponto (1,1) dentro do poligono (0,0) (4,0) (4,4) (0,4)",
	"area do circulo raio 5",
	"intersecao dos circulos (0,0) r 5 e (6,0) r 5",
	"area do poligono (0,0) (4,0) (4,4) (0,4)",
	"rotacao do ponto (1,0) de 90 graus",
}

func answer(prompt string) {
	r, err := agent.Solve(prompt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Não consegui resolver isso: %s\n", err)
		return
	}
	fmt.Println(agent.Render(r))
}

// Run executa a CLI: pergunta única quando arguments não é vazio,
// modo conversa quando é vazio. "--serve" sobe a interface web.
func Run(arguments string) {
	if arguments == "--serve" || strings.HasPrefix(arguments, "--serve ") {
		web.Serve(3100)
		return
	}
	if arguments != "" {
		answer(arguments)
		return
	}

	fmt.Print(banner)
	fmt.Println("Exemplos:")
	for _, e := range examples {
		fmt.Println("  • " + e)
	}
	fmt.Println()
	fmt.Println("Digite 'sair' para encerrar.")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("ARA 310 › ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "sair" || line == "exit" || line == "quit" {
			break
		}
		if line != "" {
			answer(line)
			fmt.Println()
		}
	}
}
