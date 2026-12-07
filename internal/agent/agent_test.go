package agent

import (
	"strings"
	"testing"
)

func answer(t *testing.T, prompt string) string {
	t.Helper()
	r, err := Solve(prompt)
	if err != nil {
		t.Fatalf("Solve(%q) devolveu erro: %v", prompt, err)
	}
	return r.Answer
}

func TestAgentDistancia(t *testing.T) {
	if got := answer(t, "distancia de (0,0) a (3,4)"); got != "5" {
		t.Errorf("distância = %q, quero 5", got)
	}
}

func TestAgentPontoMedio(t *testing.T) {
	if got := answer(t, "ponto medio de (0,0) e (4,6)"); got != "(2, 3)" {
		t.Errorf("ponto médio = %q, quero (2, 3)", got)
	}
}

func TestAgentVetores(t *testing.T) {
	if got := answer(t, "comprimento do vetor (3,4)"); got != "5" {
		t.Errorf("comprimento = %q, quero 5", got)
	}
	if got := answer(t, "produto escalar (1,2) e (3,4)"); got != "11" {
		t.Errorf("produto escalar = %q, quero 11", got)
	}
	if got := answer(t, "produto vetorial (1,2) e (3,4)"); got != "-2" {
		t.Errorf("produto vetorial = %q, quero -2", got)
	}
	if got := answer(t, "angulo entre (1,0) e (0,1)"); got != "90°" {
		t.Errorf("ângulo = %q, quero 90°", got)
	}
	if got := answer(t, "projecao de (3,4) sobre (1,0)"); got != "(3, 0)" {
		t.Errorf("projeção = %q, quero (3, 0)", got)
	}
}

func TestAgentSegmentos(t *testing.T) {
	if got := answer(t, "intersecao dos segmentos (0,0) (2,2) e (0,2) (2,0)"); got != "Os segmentos se cruzam em (1, 1)" {
		t.Errorf("interseção = %q", got)
	}
	if got := answer(t, "distancia do ponto (1,2) a reta (0,0) (4,0)"); got != "2" {
		t.Errorf("distância ponto-reta = %q, quero 2", got)
	}
	if got := answer(t, "distancia do ponto (5,1) a segmento (0,0) (4,0)"); got != "1.4142135624" {
		t.Errorf("distância ponto-segmento = %q, quero 1.4142135624", got)
	}
}

func TestAgentPoligonos(t *testing.T) {
	if got := answer(t, "area do poligono (0,0) (4,0) (4,4) (0,4)"); got != "16" {
		t.Errorf("área do polígono = %q, quero 16", got)
	}
	if got := answer(t, "perimetro do poligono (0,0) (4,0) (4,4) (0,4)"); got != "16" {
		t.Errorf("perímetro do polígono = %q, quero 16", got)
	}
	if got := answer(t, "centroide do poligono (0,0) (4,0) (4,4) (0,4)"); got != "(2, 2)" {
		t.Errorf("centróide = %q, quero (2, 2)", got)
	}
	if got := answer(t, "ponto (1,1) dentro do poligono (0,0) (4,0) (4,4) (0,4)"); !strings.Contains(got, "Sim") {
		t.Errorf("ponto dentro = %q, quero Sim", got)
	}
	if got := answer(t, "ponto (5,5) dentro do poligono (0,0) (4,0) (4,4) (0,4)"); !strings.Contains(got, "Não") {
		t.Errorf("ponto fora = %q, quero Não", got)
	}
	if got := answer(t, "area do poligono regular de 6 lados 2"); got != "10.3923048454" {
		t.Errorf("área do hexágono = %q, quero 10.3923048454", got)
	}
}

func TestAgentHull(t *testing.T) {
	r, err := Solve("hull de (0,0) (1,1) (2,0) (1,2)")
	if err != nil {
		t.Fatal(err)
	}
	if r.Answer != "(0, 0), (2, 0), (1, 2)" {
		t.Errorf("hull = %q, quero (0, 0), (2, 0), (1, 2)", r.Answer)
	}
	if r.SVG == "" {
		t.Error("hull deveria gerar SVG")
	}
}

func TestAgentTriangulo(t *testing.T) {
	if got := answer(t, "area do triangulo (0,0) (4,0) (0,3)"); got != "6" {
		t.Errorf("área do triângulo = %q, quero 6", got)
	}
	if got := answer(t, "perimetro do triangulo (0,0) (4,0) (0,3)"); got != "12" {
		t.Errorf("perímetro do triângulo = %q, quero 12", got)
	}
	if got := answer(t, "baricentro do triangulo (0,0) (4,0) (0,3)"); got != "(1.3333333333, 1)" {
		t.Errorf("baricentro = %q, quero (1.3333333333, 1)", got)
	}
	r, err := Solve("triangulo (0,0) (4,0) (0,3)")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Answer, "escaleno e retângulo") {
		t.Errorf("análise do triângulo = %q, quero a classificação", r.Answer)
	}
	if r.SVG == "" {
		t.Error("triângulo deveria gerar SVG")
	}
}

func TestAgentCirculo(t *testing.T) {
	if got := answer(t, "area do circulo raio 5"); got != "78.5398163397" {
		t.Errorf("área do círculo = %q, quero 78.5398163397", got)
	}
	if got := answer(t, "circunferencia do circulo raio 5"); got != "31.4159265359" {
		t.Errorf("circunferência = %q, quero 31.4159265359", got)
	}
	if got := answer(t, "intersecao dos circulos (0,0) r 5 e (6,0) r 5"); got != "2 pontos: (3, -4) e (3, 4)" {
		t.Errorf("interseção de círculos = %q", got)
	}
	if got := answer(t, "intersecao dos circulos (0,0) r 5 e (20,0) r 5"); !strings.Contains(got, "não se intersectam") {
		t.Errorf("círculos separados = %q", got)
	}
	if got := answer(t, "area da intersecao dos circulos (0,0) r 5 e (6,0) r 5"); got != "22.3647609001" {
		t.Errorf("área da interseção = %q, quero 22.3647609001", got)
	}
	if got := answer(t, "ponto (3,4) dentro do circulo (0,0) r 5"); !strings.Contains(got, "Sim") {
		t.Errorf("ponto dentro do círculo = %q, quero Sim", got)
	}
}

func TestAgentTransformacoes(t *testing.T) {
	if got := answer(t, "translacao do ponto (1,2) por (3,4)"); got != "(4, 6)" {
		t.Errorf("translação = %q, quero (4, 6)", got)
	}
	if got := answer(t, "rotacao do ponto (1,0) de 90 graus"); got != "(0, 1)" {
		t.Errorf("rotação = %q, quero (0, 1)", got)
	}
	if got := answer(t, "escala do ponto (2,3) por 2"); got != "(4, 6)" {
		t.Errorf("escala = %q, quero (4, 6)", got)
	}
	if got := answer(t, "reflexao do ponto (3,4) no eixo x"); got != "(3, -4)" {
		t.Errorf("reflexão = %q, quero (3, -4)", got)
	}
}

func TestAgentRender(t *testing.T) {
	r, err := Solve("distancia de (0,0) a (3,4)")
	if err != nil {
		t.Fatal(err)
	}
	out := Render(r)
	if !strings.Contains(out, "ARA 310 · Distância entre pontos") {
		t.Errorf("render não traz o título: %q", out)
	}
	if !strings.Contains(out, "Resultado: 5") {
		t.Errorf("render não traz o resultado: %q", out)
	}
	if !strings.Contains(out, "Passo a passo:") {
		t.Errorf("render não traz os passos: %q", out)
	}
	if !strings.Contains(out, "LaTeX") {
		t.Errorf("render não traz o LaTeX: %q", out)
	}
	if len(r.Steps) == 0 {
		t.Error("resposta deveria ter passos")
	}
}

func TestAgentErros(t *testing.T) {
	if _, err := Solve(""); err == nil {
		t.Error("pedido vazio deveria dar erro")
	}
	if _, err := Solve("fale sobre o tempo"); err == nil {
		t.Error("pedido sem sentido deveria dar erro")
	}
	if _, err := Solve("distancia de (0,0) a (3,4)"); err != nil {
		t.Errorf("pedido válido não deveria dar erro: %v", err)
	}
}

func TestAgentCircuncentroIncentro(t *testing.T) {
	if got := answer(t, "circuncentro do triangulo (0,0) (4,0) (0,3)"); got != "(2, 1.5)" {
		t.Errorf("circuncentro = %q, quero (2, 1.5)", got)
	}
	if got := answer(t, "incentro do triangulo (0,0) (4,0) (0,3)"); got != "(1, 1)" {
		t.Errorf("incentro = %q, quero (1, 1)", got)
	}
}

func TestAgentSegmentosColineares(t *testing.T) {
	if got := answer(t, "intersecao dos segmentos (0,0) (2,0) e (1,0) (3,0)"); got != "Os segmentos são colineares" {
		t.Errorf("colineares = %q", got)
	}
	if got := answer(t, "intersecao dos segmentos (0,0) (2,0) e (0,1) (2,1)"); got != "Os segmentos são paralelos e não se cruzam" {
		t.Errorf("paralelos = %q", got)
	}
}

func TestAgentPontoForaCirculo(t *testing.T) {
	if got := answer(t, "ponto (4,4) dentro do circulo (0,0) r 5"); !strings.Contains(got, "Não") {
		t.Errorf("ponto fora do círculo = %q, quero Não", got)
	}
}

func TestAgentAcentos(t *testing.T) {
	// O parser aceita acentos: "ângulo", "triângulo", "polígono".
	if got := answer(t, "ângulo entre (1,0) e (0,1)"); got != "90°" {
		t.Errorf("ângulo com acento = %q, quero 90°", got)
	}
	if got := answer(t, "área do triângulo (0,0) (4,0) (0,3)"); got != "6" {
		t.Errorf("área com acento = %q, quero 6", got)
	}
}
