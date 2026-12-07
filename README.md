<div align="center">

<img src="assets/logo.png" alt="ARA 310" width="180"/>

# ARA 310

### Um agente com uma função específica: **geometria computacional 2D em Go**

[![Go](https://img.shields.io/badge/Go-1.21-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![Versão](https://img.shields.io/badge/versão-0.1.0-FF7A00?style=flat-square)](CHANGELOG.md)
[![Licença](https://img.shields.io/badge/licença-MIT-green?style=flat-square)](LICENSE)

Distâncias, triângulos, círculos, polígonos e fecho convexo — em **português**, com **passo a passo**, **LaTeX** e **desenho SVG** do resultado.
Nada de dependências externas: só o compilador **Go** e a biblioteca padrão.

<img src="assets/banner.png" alt="ARA 310 — geometria computacional 2D em Go" width="100%"/>

</div>

---

## 🎬 Demonstração

<div align="center">

<img src="assets/demo.gif" alt="Demonstração do ARA 310" width="90%"/>

</div>

---

## ✨ O que ele faz

| Área | Operações |
|---|---|
| **Pontos e vetores** | distância entre pontos, ponto médio, comprimento de vetor, produtos escalar e vetorial, ângulo entre vetores e projeção |
| **Retas e segmentos** | interseção de segmentos (cruzam, paralelos, colineares), distância ponto-reta e ponto-segmento |
| **Polígonos** | área (fórmula do cadarço), perímetro, centróide, ponto dentro (ray casting) e fecho convexo por varredura de Graham |
| **Triângulos** | área, perímetro, baricentro, circuncentro e raio circunscrito, incentro e raio inscrito, classificação |
| **Círculos** | área, circunferência, interseção de dois círculos e área da interseção |
| **Transformações** | translação, rotação, escala e reflexão de um ponto; área de polígono regular |

Tudo em **float64**, com tolerância de 10⁻⁹ nas comparações — do jeito Go de ser: rápido, simples e sem surpresa.

## 🚀 Instalação

### Pré-requisitos

- **Go 1.21+**
- `make`

```bash
# Ubuntu / Debian
sudo apt install golang-go
```

### Compilar

```bash
git clone https://github.com/allyxzs/ara310.git
cd ara310
make
```

O executável fica em `bin/ara310`.

## 💻 Como usar

### Pergunta única

```bash
./bin/ara310 "distancia de (0,0) a (3,4)"
```

```text
ARA 310 · Distância entre pontos
  Entrada  : de (0, 0) a (3, 4)
  Resultado: 5
  Passo a passo:
    1. Uso d = √((x₂ − x₁)² + (y₂ − y₁)²).
  LaTeX    : d = \sqrt{(3)^2 + (4)^2} = 5
```

### Modo conversa

```bash
./bin/ara310
```

```text
ARA 310 › hull de (0,0) (1,1) (2,0) (1,2)
ARA 310 · Fecho convexo (Graham)
  Resultado: (0, 0), (2, 0), (1, 2)
  ...
ARA 310 › sair
```

### Interface web local

```bash
./bin/ara310 --serve
# abra http://127.0.0.1:3100
```

A página aceita o pedido em linguagem natural, responde via `POST /api/solve` em JSON e desenha um **SVG** com os pontos e o polígono/hull do resultado:

```bash
curl -X POST http://127.0.0.1:3100/api/solve \
  -H 'Content-Type: application/json' \
  -d '{"prompt": "hull de (0,0) (1,1) (2,0) (1,2)"}'
```

```json
{"operation": "Fecho convexo (Graham)", "result": "(0, 0), (2, 0), (1, 2)", "latex": "...", "steps": ["..."], "svg": "<svg ...>...</svg>"}
```

## 📸 Prints

### Interface web

![Interface web do ARA 310](assets/screenshot-web.png)

### Terminal

![ARA 310 no terminal](assets/screenshot-cli.png)

### Fecho convexo

![Fecho convexo de 28 pontos aleatórios](assets/screenshot-stats.png)

## 🧮 Exemplos

```bash
./bin/ara310 "distancia de (0,0) a (3,4)"                    # → 5
./bin/ara310 "ponto medio de (0,0) e (4,6)"                   # → (2, 3)
./bin/ara310 "angulo entre (1,0) e (0,1)"                     # → 90°
./bin/ara310 "intersecao dos segmentos (0,0) (2,2) e (0,2) (2,0)"  # → (1, 1)
./bin/ara310 "area do triangulo (0,0) (4,0) (0,3)"            # → 6
./bin/ara310 "triangulo (0,0) (4,0) (0,3)"                    # → área 6, perímetro 12, escaleno e retângulo
./bin/ara310 "hull de (0,0) (1,1) (2,0) (1,2)"               # → (0, 0), (2, 0), (1, 2)
./bin/ara310 "ponto (1,1) dentro do poligono (0,0) (4,0) (4,4) (0,4)"  # → Sim
./bin/ara310 "area do poligono (0,0) (4,0) (4,4) (0,4)"       # → 16
./bin/ara310 "area do circulo raio 5"                         # → 78.5398163397
./bin/ara310 "intersecao dos circulos (0,0) r 5 e (6,0) r 5"  # → (3, -4) e (3, 4)
./bin/ara310 "rotacao do ponto (1,0) de 90 graus"             # → (0, 1)
./bin/ara310 "area do poligono regular de 6 lados 2"          # → 10.3923048454
```

Ou rode todos de uma vez:

```bash
sh examples/exemplos.sh
```

## 🧪 Testes

```bash
go test ./...
```

Os testes cobrem o motor de geometria e o agente de ponta a ponta, com pedidos em português — 31 testes, incluindo interseção de segmentos colineares, polígono côncavo em L e círculos tangentes e contidos.

## 📁 Estrutura

```text
ara310/
├── cmd/
│   └── ara310/main.go            # ponto de entrada
├── internal/
│   ├── geometry/geometry.go      # pontos, vetores, polígonos, círculos, hull...
│   ├── agent/agent.go            # interpreta os pedidos em português
│   ├── cli/cli.go                # terminal: pergunta única e modo conversa
│   └── web/web.go                # servidor HTTP local (net/http)
├── examples/
│   └── exemplos.sh               # exemplos de uso no terminal
├── tools/
│   └── generate_assets.py        # gera logo, banner, prints e GIF
├── assets/                       # logo, banner, prints e GIF
├── go.mod
├── Makefile
├── CHANGELOG.md
└── LICENSE
```

## 🧠 Por que Go?

- **Biblioteca padrão completa:** `net/http` para o servidor web e `math` para a geometria — o projeto inteiro compila com um único `make`, sem baixar nada.
- **Rápido e simples:** a varredura de Graham, o ray casting e a fórmula do cadarço rodam em microssegundos, com código direto de ler.
- **Testes embutidos:** `go test` roda os 31 testes sem nenhuma dependência extra.

## 🔒 Segurança e limites

- A interface web escuta **apenas em `127.0.0.1`** — nada é exposto na rede.
- Os números são `float64` com tolerância de 10⁻⁹: pontos quase idênticos contam como iguais, e o fecho convexo descarta pontos colineares internos.
- O fecho convexo devolve só os vértices extremos; pontos sobre as arestas do hull não aparecem no resultado.

## 📜 Licença

MIT — veja [LICENSE](LICENSE).

---

<div align="center">

**ARA 310** · geometria computacional 2D em Go · projeto de **allyxzs**

</div>
