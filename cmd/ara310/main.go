// ARA 310 — geometria computacional 2D em Go.
// Command ara310 é o ponto de entrada do ARA 310.
// Uso: ara310 "distancia de (0,0) a (3,4)" | ara310 | ara310 --serve
package main

import (
	"os"
	"strings"

	"github.com/allyxzs/ara310/internal/cli"
)

func main() {
	cli.Run(strings.Join(os.Args[1:], " "))
}
