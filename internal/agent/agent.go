// Package agent interpreta pedidos em português e resolve com o
// motor de geometria (internal/geometry).
package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/allyxzs/ara310/internal/geometry"
)

// Result é a resposta completa do agente para um pedido.
type Result struct {
	Operation  string
	Prompt     string
	Expression string
	Answer     string
	Latex      string
	Steps      []string
	// SVG é um desenho do resultado quando a geometria envolve
	// pontos ou polígonos (usado pela interface web).
	SVG string
}

var (
	pointRe  = regexp.MustCompile(`\(\s*(-?\d+(?:\.\d+)?)\s*,\s*(-?\d+(?:\.\d+)?)\s*\)`)
	numberRe = regexp.MustCompile(`-?\d+(?:\.\d+)?`)
	radiusRe = regexp.MustCompile(`(?:raio|r)\s*(-?\d+(?:\.\d+)?)`)
)

// normalize deixa o texto minúsculo e sem acentos.
func normalize(s string) string {
	s = strings.ToLower(s)
	replacer := strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a",
		"é", "e", "ê", "e",
		"í", "i",
		"ó", "o", "ô", "o", "õ", "o",
		"ú", "u",
		"ç", "c",
	)
	return replacer.Replace(s)
}

// parsePoints extrai todos os pontos "(x, y)" do texto.
func parsePoints(text string) []geometry.Point {
	matches := pointRe.FindAllStringSubmatch(text, -1)
	points := make([]geometry.Point, 0, len(matches))
	for _, m := range matches {
		x, _ := strconv.ParseFloat(m[1], 64)
		y, _ := strconv.ParseFloat(m[2], 64)
		points = append(points, geometry.Point{X: x, Y: y})
	}
	return points
}

// parseNumbers extrai os números que estão fora dos pontos "(x, y)".
func parseNumbers(text string) []float64 {
	clean := pointRe.ReplaceAllString(text, " ")
	matches := numberRe.FindAllString(clean, -1)
	nums := make([]float64, 0, len(matches))
	for _, m := range matches {
		v, err := strconv.ParseFloat(m, 64)
		if err == nil {
			nums = append(nums, v)
		}
	}
	return nums
}

// parseRadii extrai os raios escritos como "r 5" ou "raio 5".
func parseRadii(text string) []float64 {
	matches := radiusRe.FindAllStringSubmatch(text, -1)
	radii := make([]float64, 0, len(matches))
	for _, m := range matches {
		v, err := strconv.ParseFloat(m[1], 64)
		if err == nil {
			radii = append(radii, v)
		}
	}
	return radii
}

func needPoints(points []geometry.Point, n int) error {
	if len(points) < n {
		return fmt.Errorf("faltam pontos no pedido: preciso de %d ponto(s)", n)
	}
	return nil
}

func needNumbers(nums []float64, n int) error {
	if len(nums) < n {
		return fmt.Errorf("faltam números no pedido")
	}
	return nil
}

func makeResult(op, prompt, expr, answer, latex string, steps ...string) Result {
	return Result{
		Operation:  op,
		Prompt:     prompt,
		Expression: expr,
		Answer:     answer,
		Latex:      latex,
		Steps:      steps,
	}
}

func fmtP(p geometry.Point) string { return p.String() }

func fmtF(v float64) string { return geometry.Format(v) }

func pointsList(points []geometry.Point) string {
	parts := make([]string, len(points))
	for i, p := range points {
		parts[i] = p.String()
	}
	return strings.Join(parts, ", ")
}

// Render formata o resultado para o terminal.
func Render(r Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 310 · %s\n", r.Operation)
	fmt.Fprintf(&b, "  Entrada  : %s\n", r.Expression)
	fmt.Fprintf(&b, "  Resultado: %s\n", r.Answer)
	if len(r.Steps) > 0 {
		b.WriteString("  Passo a passo:\n")
		for i, s := range r.Steps {
			fmt.Fprintf(&b, "    %d. %s\n", i+1, s)
		}
	}
	fmt.Fprintf(&b, "  LaTeX    : %s\n", r.Latex)
	return b.String()
}

// Solve interpreta o pedido em português e devolve o resultado.
// Devolve erro quando o pedido não pode ser interpretado ou resolvido.
func Solve(prompt string) (Result, error) {
	text := strings.TrimSpace(prompt)
	low := normalize(text)
	if text == "" {
		return Result{}, fmt.Errorf("escreva um pedido, por exemplo: 'distancia de (0,0) a (3,4)'")
	}
	points := parsePoints(text)
	nums := parseNumbers(low)
	radii := parseRadii(low)

	// Fecho convexo (hull).
	if strings.Contains(low, "hull") || strings.Contains(low, "fecho convexo") {
		if err := needPoints(points, 1); err != nil {
			return Result{}, err
		}
		hull := geometry.ConvexHull(points)
		r := makeResult("Fecho convexo (Graham)",
			prompt,
			"hull de "+pointsList(points),
			pointsList(hull),
			`\operatorname{hull} = `+hullLatex(hull),
			"Ordeno os pontos por x (e por y, em caso de empate).",
			"Construo a cadeia inferior e a superior, descartando giros horários.",
			fmt.Sprintf("O fecho convexo tem %d vértices.", len(hull)),
		)
		r.SVG = geometry.SVGPlot(points, nil, hull)
		return r, nil
	}

	// Interseção de dois círculos / área da interseção.
	if strings.Contains(low, "circulo") || strings.Contains(low, "circulos") {
		if strings.Contains(low, "intersecao") {
			if err := needPoints(points, 2); err != nil {
				return Result{}, err
			}
			if len(radii) < 2 {
				return Result{}, fmt.Errorf("informe os dois raios, como '(0,0) r 5 e (6,0) r 5'")
			}
			c1 := geometry.Circle{Center: points[0], R: radii[0]}
			c2 := geometry.Circle{Center: points[1], R: radii[1]}
			if strings.Contains(low, "area") {
				area := geometry.CircleIntersectionArea(c1, c2)
				return makeResult("Área de interseção de círculos",
					prompt,
					fmt.Sprintf("círculos %s r %s e %s r %s", fmtP(points[0]), fmtF(radii[0]), fmtP(points[1]), fmtF(radii[1])),
					fmtF(area),
					`A_{\cap} = `+fmtF(area),
					fmt.Sprintf("A distância entre os centros é %s.", fmtF(geometry.Distance(points[0], points[1]))),
					"Aplico a fórmula da lente (dois segmentos circulares).",
				), nil
			}
			inter := geometry.CircleIntersections(c1, c2)
			if len(inter) == 0 {
				return makeResult("Interseção de círculos",
					prompt,
					fmt.Sprintf("círculos %s r %s e %s r %s", fmtP(points[0]), fmtF(radii[0]), fmtP(points[1]), fmtF(radii[1])),
					"Os círculos não se intersectam",
					`\emptyset`,
					fmt.Sprintf("A distância entre os centros é %s.", fmtF(geometry.Distance(points[0], points[1]))),
					"Ela é maior que a soma dos raios (ou menor que a diferença).",
				), nil
			}
			if len(inter) == 1 {
				return makeResult("Interseção de círculos",
					prompt,
					fmt.Sprintf("círculos %s r %s e %s r %s", fmtP(points[0]), fmtF(radii[0]), fmtP(points[1]), fmtF(radii[1])),
					"1 ponto (tangentes): "+fmtP(inter[0]),
					`P = `+latexPoint(inter[0]),
					"A distância entre os centros é igual à soma (ou à diferença) dos raios.",
					"Os círculos são tangentes num único ponto.",
				), nil
			}
			return makeResult("Interseção de círculos",
				prompt,
				fmt.Sprintf("círculos %s r %s e %s r %s", fmtP(points[0]), fmtF(radii[0]), fmtP(points[1]), fmtF(radii[1])),
				"2 pontos: "+fmtP(inter[0])+" e "+fmtP(inter[1]),
				`P_1 = `+latexPoint(inter[0])+`,\ P_2 = `+latexPoint(inter[1]),
				fmt.Sprintf("A distância entre os centros é %s.", fmtF(geometry.Distance(points[0], points[1]))),
				"Calculo a reta radical e os dois pontos de corte.",
			), nil
		}
		// Ponto dentro do círculo.
		if strings.Contains(low, "dentro") {
			if err := needPoints(points, 2); err != nil {
				return Result{}, err
			}
			if len(radii) < 1 {
				return Result{}, fmt.Errorf("informe o raio, como '(0,0) r 5'")
			}
			c := geometry.Circle{Center: points[1], R: radii[0]}
			inside := c.Contains(points[0])
			d := geometry.Distance(points[0], points[1])
			ans := "Não"
			if inside {
				ans = "Sim"
			}
			return makeResult("Ponto dentro do círculo",
				prompt,
				fmt.Sprintf("%s dentro do círculo %s r %s?", fmtP(points[0]), fmtP(points[1]), fmtF(radii[0])),
				fmt.Sprintf("%s, %s está dentro do círculo", ans, fmtP(points[0])),
				fmt.Sprintf(`d = %s \le %s`, fmtF(d), fmtF(radii[0])),
				fmt.Sprintf("A distância do ponto ao centro é %s.", fmtF(d)),
				fmt.Sprintf("O raio é %s.", fmtF(radii[0])),
			), nil
		}
		// Área / circunferência do círculo.
		if len(radii) >= 1 {
			r := radii[0]
			if strings.Contains(low, "circunferencia") || strings.Contains(low, "perimetro") {
				c := geometry.Circle{R: r}
				return makeResult("Circunferência do círculo",
					prompt,
					fmt.Sprintf("raio %s", fmtF(r)),
					fmtF(c.Circumference()),
					`C = 2\pi r = `+fmtF(c.Circumference()),
					"Uso C = 2πr.",
					fmt.Sprintf("C = 2 · π · %s.", fmtF(r)),
				), nil
			}
			c := geometry.Circle{R: r}
			return makeResult("Área do círculo",
				prompt,
				fmt.Sprintf("raio %s", fmtF(r)),
				fmtF(c.Area()),
				`A = \pi r^2 = `+fmtF(c.Area()),
				"Uso A = πr².",
				fmt.Sprintf("A = π · %s².", fmtF(r)),
			), nil
		}
	}

	// Triângulo: análise completa ou uma medida.
	if strings.Contains(low, "triangulo") {
		if err := needPoints(points, 3); err != nil {
			return Result{}, err
		}
		t := geometry.Triangle{A: points[0], B: points[1], C: points[2]}
		poly := geometry.Polygon{points[0], points[1], points[2]}
		if strings.Contains(low, "area") {
			return triangleResult("Área do triângulo", prompt, points, fmtF(t.Area()),
				`A = \frac{1}{2}|(x_B - x_A)(y_C - y_A) - (x_C - x_A)(y_B - y_A)| = `+fmtF(t.Area()),
				"Uso a fórmula do determinante (metade do módulo do produto vetorial)."), nil
		}
		if strings.Contains(low, "perimetro") {
			return triangleResult("Perímetro do triângulo", prompt, points, fmtF(t.Perimeter()),
				`P = a + b + c = `+fmtF(t.Perimeter()),
				"Somo os três lados."), nil
		}
		if strings.Contains(low, "baricentro") || strings.Contains(low, "centroide") {
			g := t.Centroid()
			return triangleResult("Baricentro do triângulo", prompt, points, fmtP(g),
				`G = \left(\frac{x_A+x_B+x_C}{3}, \frac{y_A+y_B+y_C}{3}\right) = `+latexPoint(g),
				"O baricentro é a média dos três vértices."), nil
		}
		if strings.Contains(low, "circuncentro") {
			o := t.Circumcenter()
			return triangleResult("Circuncentro do triângulo", prompt, points, fmtP(o),
				`O = `+latexPoint(o),
				"O circuncentro é o encontro das mediatrizes.",
				fmt.Sprintf("Raio circunscrito R = %s.", fmtF(t.Circumradius()))), nil
		}
		if strings.Contains(low, "incentro") {
			i := t.Incenter()
			return triangleResult("Incentro do triângulo", prompt, points, fmtP(i),
				`I = `+latexPoint(i),
				"O incentro é o encontro das bissetrizes.",
				fmt.Sprintf("Raio inscrito r = %s.", fmtF(t.Inradius()))), nil
		}
		// Análise completa.
		area := t.Area()
		r := makeResult("Triângulo",
			prompt,
			"triângulo "+pointsList(points),
			fmt.Sprintf("área %s, perímetro %s, %s", fmtF(area), fmtF(t.Perimeter()), t.Classify()),
			fmt.Sprintf(`A = %s,\ P = %s`, fmtF(area), fmtF(t.Perimeter())),
			fmt.Sprintf("Área: %s.", fmtF(area)),
			fmt.Sprintf("Perímetro: %s.", fmtF(t.Perimeter())),
			fmt.Sprintf("Baricentro: %s.", fmtP(t.Centroid())),
			fmt.Sprintf("Circuncentro: %s (R = %s).", fmtP(t.Circumcenter()), fmtF(t.Circumradius())),
			fmt.Sprintf("Incentro: %s (r = %s).", fmtP(t.Incenter()), fmtF(t.Inradius())),
			fmt.Sprintf("Classificação: %s.", t.Classify()),
		)
		r.SVG = geometry.SVGPlot(nil, poly, nil)
		return r, nil
	}

	// Ponto dentro do polígono.
	if strings.Contains(low, "dentro do poligono") || strings.Contains(low, "dentro de poligono") {
		if err := needPoints(points, 4); err != nil {
			return Result{}, err
		}
		poly := geometry.Polygon(points[1:])
		inside := poly.PointInPolygon(points[0])
		ans := "Não"
		if inside {
			ans = "Sim"
		}
		r := makeResult("Ponto dentro do polígono",
			prompt,
			fmt.Sprintf("%s dentro do polígono %s?", fmtP(points[0]), pointsList(points[1:])),
			fmt.Sprintf("%s, %s está dentro do polígono", ans, fmtP(points[0])),
			`\text{ray casting}`,
			"Traço um raio horizontal a partir do ponto e conto os cruzamentos com as arestas.",
			"Um número ímpar de cruzamentos significa que o ponto está dentro.",
		)
		r.SVG = geometry.SVGPlot([]geometry.Point{points[0]}, poly, nil)
		return r, nil
	}

	// Área, perímetro e centróide do polígono.
	if strings.Contains(low, "poligono") {
		// Polígono regular.
		if strings.Contains(low, "regular") {
			if err := needNumbers(nums, 2); err != nil {
				return Result{}, fmt.Errorf("informe o número de lados e o comprimento do lado, como 'poligono regular de 6 lados 2'")
			}
			n := int(nums[0])
			side := nums[1]
			area := geometry.RegularPolygonArea(n, side)
			return makeResult("Área do polígono regular",
				prompt,
				fmt.Sprintf("polígono regular de %d lados de %s", n, fmtF(side)),
				fmtF(area),
				fmt.Sprintf(`A = \frac{%d \cdot %s^2}{4\tan(\pi/%d)} = %s`, n, fmtF(side), n, fmtF(area)),
				fmt.Sprintf("Um polígono regular de %d lados se divide em %d triângulos isósceles.", n, n),
				"Aplico A = n·s² / (4·tan(π/n)).",
			), nil
		}
		if err := needPoints(points, 3); err != nil {
			return Result{}, err
		}
		poly := geometry.Polygon(points)
		if strings.Contains(low, "area") {
			r := makeResult("Área do polígono",
				prompt,
				"polígono "+pointsList(points),
				fmtF(poly.Area()),
				`A = \frac{1}{2}\left|\sum x_i y_{i+1} - x_{i+1} y_i\right| = `+fmtF(poly.Area()),
				"Uso a fórmula do cadarço (shoelace): somo os produtos cruzados dos vértices.",
			)
			r.SVG = geometry.SVGPlot(nil, poly, nil)
			return r, nil
		}
		if strings.Contains(low, "perimetro") {
			r := makeResult("Perímetro do polígono",
				prompt,
				"polígono "+pointsList(points),
				fmtF(poly.Perimeter()),
				`P = \sum |P_i P_{i+1}| = `+fmtF(poly.Perimeter()),
				"Somo o comprimento de cada aresta.",
			)
			r.SVG = geometry.SVGPlot(nil, poly, nil)
			return r, nil
		}
		if strings.Contains(low, "centroide") {
			c := poly.Centroid()
			r := makeResult("Centróide do polígono",
				prompt,
				"polígono "+pointsList(points),
				fmtP(c),
				`C = `+latexPoint(c),
				"Uso a fórmula do centróide a partir do cadarço.",
			)
			r.SVG = geometry.SVGPlot(nil, poly, nil)
			return r, nil
		}
	}

	// Distância ponto-reta / ponto-segmento.
	if strings.Contains(low, "distancia do ponto") {
		if err := needPoints(points, 3); err != nil {
			return Result{}, err
		}
		if strings.Contains(low, "segmento") {
			d := geometry.DistancePointToSegment(points[0], points[1], points[2])
			return makeResult("Distância ponto-segmento",
				prompt,
				fmt.Sprintf("de %s ao segmento %s–%s", fmtP(points[0]), fmtP(points[1]), fmtP(points[2])),
				fmtF(d),
				`d = `+fmtF(d),
				"Projeto o ponto sobre a reta do segmento.",
				"Se a projeção cai fora do segmento, uso o extremo mais próximo.",
			), nil
		}
		d := geometry.DistancePointToLine(points[0], points[1], points[2])
		return makeResult("Distância ponto-reta",
			prompt,
			fmt.Sprintf("de %s à reta %s–%s", fmtP(points[0]), fmtP(points[1]), fmtP(points[2])),
			fmtF(d),
			`d = \frac{|\overrightarrow{AB} \times \overrightarrow{AP}|}{|AB|} = `+fmtF(d),
			"Uso o módulo do produto vetorial dividido pelo comprimento da direção.",
		), nil
	}

	// Interseção de segmentos.
	if strings.Contains(low, "intersecao") && strings.Contains(low, "segmento") {
		if err := needPoints(points, 4); err != nil {
			return Result{}, err
		}
		res := geometry.IntersectSegments(
			geometry.Segment{A: points[0], B: points[1]},
			geometry.Segment{A: points[2], B: points[3]},
		)
		expr := fmt.Sprintf("segmentos %s–%s e %s–%s", fmtP(points[0]), fmtP(points[1]), fmtP(points[2]), fmtP(points[3]))
		switch res.Status {
		case "cruzam":
			return makeResult("Interseção de segmentos",
				prompt, expr,
				"Os segmentos se cruzam em "+fmtP(res.Point),
				`P = `+latexPoint(res.Point),
				"Calculo as orientações dos extremos em relação a cada segmento.",
				"As orientações têm sinais opostos, então os segmentos se cruzam.",
			), nil
		case "paralelos":
			return makeResult("Interseção de segmentos",
				prompt, expr,
				"Os segmentos são paralelos e não se cruzam",
				`\text{paralelos}`,
				"As direções dos segmentos são proporcionais.",
			), nil
		case "colineares":
			return makeResult("Interseção de segmentos",
				prompt, expr,
				"Os segmentos são colineares",
				`\text{colineares}`,
				"Os quatro pontos estão sobre a mesma reta.",
			), nil
		default:
			return makeResult("Interseção de segmentos",
				prompt, expr,
				"Os segmentos não se cruzam",
				`\emptyset`,
				"As orientações mostram que os segmentos ficam em lados opostos.",
			), nil
		}
	}

	// Distância entre dois pontos.
	if strings.Contains(low, "distancia") {
		if err := needPoints(points, 2); err != nil {
			return Result{}, err
		}
		d := geometry.Distance(points[0], points[1])
		return makeResult("Distância entre pontos",
			prompt,
			fmt.Sprintf("de %s a %s", fmtP(points[0]), fmtP(points[1])),
			fmtF(d),
			fmt.Sprintf(`d = \sqrt{(%s)^2 + (%s)^2} = %s`, fmtF(points[1].X-points[0].X), fmtF(points[1].Y-points[0].Y), fmtF(d)),
			"Uso d = √((x₂ − x₁)² + (y₂ − y₁)²).",
		), nil
	}

	// Ponto médio.
	if strings.Contains(low, "ponto medio") || strings.Contains(low, "medio de") {
		if err := needPoints(points, 2); err != nil {
			return Result{}, err
		}
		m := geometry.Midpoint(points[0], points[1])
		return makeResult("Ponto médio",
			prompt,
			fmt.Sprintf("de %s e %s", fmtP(points[0]), fmtP(points[1])),
			fmtP(m),
			`M = \left(\frac{x_1+x_2}{2}, \frac{y_1+y_2}{2}\right) = `+latexPoint(m),
			"O ponto médio é a média das coordenadas.",
		), nil
	}

	// Comprimento do vetor.
	if strings.Contains(low, "comprimento") || strings.Contains(low, "modulo do vetor") || strings.Contains(low, "tamanho do vetor") {
		if err := needPoints(points, 1); err != nil {
			return Result{}, err
		}
		v := geometry.Vector{X: points[0].X, Y: points[0].Y}
		return makeResult("Comprimento do vetor",
			prompt,
			"vetor "+fmtP(points[0]),
			fmtF(v.Length()),
			`|v| = \sqrt{x^2 + y^2} = `+fmtF(v.Length()),
			"Uso |v| = √(x² + y²).",
		), nil
	}

	// Produto escalar / vetorial.
	if strings.Contains(low, "produto escalar") {
		if err := needPoints(points, 2); err != nil {
			return Result{}, err
		}
		v := geometry.Vector{X: points[0].X, Y: points[0].Y}
		w := geometry.Vector{X: points[1].X, Y: points[1].Y}
		return makeResult("Produto escalar",
			prompt,
			fmt.Sprintf("%s · %s", fmtP(points[0]), fmtP(points[1])),
			fmtF(v.Dot(w)),
			`v \cdot w = x_1 x_2 + y_1 y_2 = `+fmtF(v.Dot(w)),
			"Multiplico as componentes correspondentes e somo.",
		), nil
	}
	if strings.Contains(low, "produto vetorial") {
		if err := needPoints(points, 2); err != nil {
			return Result{}, err
		}
		v := geometry.Vector{X: points[0].X, Y: points[0].Y}
		w := geometry.Vector{X: points[1].X, Y: points[1].Y}
		return makeResult("Produto vetorial",
			prompt,
			fmt.Sprintf("%s × %s", fmtP(points[0]), fmtP(points[1])),
			fmtF(v.Cross(w)),
			`v \times w = x_1 y_2 - y_1 x_2 = `+fmtF(v.Cross(w)),
			"O sinal diz o sentido do giro: positivo é anti-horário.",
		), nil
	}

	// Ângulo entre vetores.
	if strings.Contains(low, "angulo") {
		if err := needPoints(points, 2); err != nil {
			return Result{}, err
		}
		v := geometry.Vector{X: points[0].X, Y: points[0].Y}
		w := geometry.Vector{X: points[1].X, Y: points[1].Y}
		ang := v.Angle(w)
		return makeResult("Ângulo entre vetores",
			prompt,
			fmt.Sprintf("entre %s e %s", fmtP(points[0]), fmtP(points[1])),
			fmtF(ang)+"°",
			`\theta = \arccos\left(\frac{v \cdot w}{|v||w|}\right) = `+fmtF(ang)+`^{\circ}`,
			"Uso cos θ = (v · w) / (|v| · |w|).",
		), nil
	}

	// Projeção.
	if strings.Contains(low, "projecao") {
		if err := needPoints(points, 2); err != nil {
			return Result{}, err
		}
		v := geometry.Vector{X: points[0].X, Y: points[0].Y}
		w := geometry.Vector{X: points[1].X, Y: points[1].Y}
		proj := v.Projection(w)
		return makeResult("Projeção de vetor",
			prompt,
			fmt.Sprintf("de %s sobre %s", fmtP(points[0]), fmtP(points[1])),
			fmt.Sprintf("(%s, %s)", fmtF(proj.X), fmtF(proj.Y)),
			`\operatorname{proj}_w v = \frac{v \cdot w}{|w|^2} w`,
			"Calculo o fator (v · w) / |w|² e multiplico por w.",
		), nil
	}

	// Transformações.
	if strings.Contains(low, "translacao") || strings.Contains(low, "transladar") {
		if err := needPoints(points, 2); err != nil {
			return Result{}, err
		}
		p := geometry.Translate(points[0], points[1].X, points[1].Y)
		return makeResult("Translação",
			prompt,
			fmt.Sprintf("%s por (%s, %s)", fmtP(points[0]), fmtF(points[1].X), fmtF(points[1].Y)),
			fmtP(p),
			`P' = P + (d_x, d_y) = `+latexPoint(p),
			"Somo o deslocamento a cada coordenada.",
		), nil
	}
	if strings.Contains(low, "rotacao") || strings.Contains(low, "girar") {
		if err := needPoints(points, 1); err != nil {
			return Result{}, err
		}
		if err := needNumbers(nums, 1); err != nil {
			return Result{}, fmt.Errorf("informe o ângulo em graus, como 'rotacao do ponto (1,0) de 90 graus'")
		}
		center := geometry.Point{}
		if len(points) >= 2 {
			center = points[1]
		}
		p := geometry.Rotate(points[0], nums[0], center)
		return makeResult("Rotação",
			prompt,
			fmt.Sprintf("%s de %s° em torno de %s", fmtP(points[0]), fmtF(nums[0]), fmtP(center)),
			fmtP(p),
			`P' = `+latexPoint(p),
			"Aplico x' = x·cos θ − y·sen θ e y' = x·sen θ + y·cos θ.",
		), nil
	}
	if strings.Contains(low, "escala") {
		if err := needPoints(points, 1); err != nil {
			return Result{}, err
		}
		if err := needNumbers(nums, 1); err != nil {
			return Result{}, fmt.Errorf("informe o fator de escala, como 'escala do ponto (2,3) por 2'")
		}
		p := geometry.Scale(points[0], nums[0], geometry.Point{})
		return makeResult("Escala",
			prompt,
			fmt.Sprintf("%s por %s", fmtP(points[0]), fmtF(nums[0])),
			fmtP(p),
			`P' = k \cdot P = `+latexPoint(p),
			"Multiplico cada coordenada pelo fator.",
		), nil
	}
	if strings.Contains(low, "reflexao") || strings.Contains(low, "refletir") {
		if err := needPoints(points, 1); err != nil {
			return Result{}, err
		}
		if strings.Contains(low, "eixo x") {
			p := geometry.ReflectX(points[0])
			return makeResult("Reflexão",
				prompt,
				fmt.Sprintf("%s no eixo x", fmtP(points[0])),
				fmtP(p),
				`P' = (x, -y) = `+latexPoint(p),
				"Refletir no eixo x troca o sinal de y.",
			), nil
		}
		if strings.Contains(low, "eixo y") {
			p := geometry.ReflectY(points[0])
			return makeResult("Reflexão",
				prompt,
				fmt.Sprintf("%s no eixo y", fmtP(points[0])),
				fmtP(p),
				`P' = (-x, y) = `+latexPoint(p),
				"Refletir no eixo y troca o sinal de x.",
			), nil
		}
		if len(points) >= 3 {
			p := geometry.ReflectLine(points[0], points[1], points[2])
			return makeResult("Reflexão",
				prompt,
				fmt.Sprintf("%s na reta %s–%s", fmtP(points[0]), fmtP(points[1]), fmtP(points[2])),
				fmtP(p),
				`P' = `+latexPoint(p),
				"Espelho o ponto na reta: projeto e dobro a distância.",
			), nil
		}
		return Result{}, fmt.Errorf("informe o eixo ou a reta, como 'reflexao do ponto (3,4) no eixo x'")
	}

	return Result{}, fmt.Errorf("não consegui interpretar esse pedido. Tente 'distancia de (0,0) a (3,4)', 'area do triangulo (0,0) (4,0) (0,3)' ou 'hull de (0,0) (1,1) (2,0) (1,2)'")
}

func triangleResult(op, prompt string, points []geometry.Point, answer, latex string, steps ...string) Result {
	r := makeResult(op, prompt, "triângulo "+pointsList(points), answer, latex, steps...)
	poly := geometry.Polygon{points[0], points[1], points[2]}
	r.SVG = geometry.SVGPlot(nil, poly, nil)
	return r
}

func hullLatex(hull []geometry.Point) string {
	parts := make([]string, len(hull))
	for i, p := range hull {
		parts[i] = latexPoint(p)
	}
	return strings.Join(parts, ", ")
}

func latexPoint(p geometry.Point) string {
	return fmt.Sprintf(`\left(%s, %s\right)`, fmtF(p.X), fmtF(p.Y))
}
