// Package geometry implementa geometria computacional 2D em
// coordenadas cartesianas: pontos, vetores, retas, segmentos,
// polígonos, triângulos, círculos e transformações.
// Tudo em float64, sem dependências externas.
package geometry

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Epsilon é a tolerância usada nas comparações de ponto flutuante.
const Epsilon = 1e-9

// Point é um ponto do plano cartesiano.
type Point struct {
	X, Y float64
}

// String devolve o ponto como "(x, y)".
func (p Point) String() string {
	return fmt.Sprintf("(%s, %s)", Format(p.X), Format(p.Y))
}

// Format formata um número com até 10 casas decimais, sem
// notação científica e sem zeros à direita.
func Format(v float64) string {
	if math.Abs(v) < 5e-11 {
		v = 0
	}
	s := fmt.Sprintf("%.10f", v)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-" {
		s = "0"
	}
	return s
}

// Vector é um vetor do plano, dado por suas componentes.
type Vector struct {
	X, Y float64
}

// ToVector devolve o vetor que vai de A até B.
func ToVector(a, b Point) Vector {
	return Vector{X: b.X - a.X, Y: b.Y - a.Y}
}

// Length é o comprimento (módulo) do vetor.
func (v Vector) Length() float64 {
	return math.Hypot(v.X, v.Y)
}

// Dot é o produto escalar entre dois vetores.
func (v Vector) Dot(o Vector) float64 {
	return v.X*o.X + v.Y*o.Y
}

// Cross é o produto vetorial (a componente z) de dois vetores.
func (v Vector) Cross(o Vector) float64 {
	return v.X*o.Y - v.Y*o.X
}

// Angle devolve o ângulo entre dois vetores, em graus (0 a 180).
func (v Vector) Angle(o Vector) float64 {
	den := v.Length() * o.Length()
	if den == 0 {
		return 0
	}
	cos := v.Dot(o) / den
	if cos > 1 {
		cos = 1
	}
	if cos < -1 {
		cos = -1
	}
	return math.Acos(cos) * 180 / math.Pi
}

// Projection é a projeção de v sobre o vetor o.
func (v Vector) Projection(o Vector) Vector {
	den := o.Dot(o)
	if den == 0 {
		return Vector{}
	}
	k := v.Dot(o) / den
	return Vector{X: o.X * k, Y: o.Y * k}
}

// Distance devolve a distância euclidiana entre dois pontos.
func Distance(a, b Point) float64 {
	return math.Hypot(b.X-a.X, b.Y-a.Y)
}

// Midpoint devolve o ponto médio do segmento AB.
func Midpoint(a, b Point) Point {
	return Point{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
}

// Segment é um segmento de reta entre dois pontos.
type Segment struct {
	A, B Point
}

// orientation devolve 0 se p, q e r são colineares, 1 se o giro
// p -> q -> r é anti-horário e -1 se é horário.
func orientation(p, q, r Point) int {
	cross := (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X)
	if math.Abs(cross) < Epsilon {
		return 0
	}
	if cross > 0 {
		return 1
	}
	return -1
}

func onSegment(p, q, r Point) bool {
	// q está sobre o segmento pr (colinear e dentro do retângulo)?
	return q.X >= math.Min(p.X, r.X)-Epsilon && q.X <= math.Max(p.X, r.X)+Epsilon &&
		q.Y >= math.Min(p.Y, r.Y)-Epsilon && q.Y <= math.Max(p.Y, r.Y)+Epsilon
}

// IntersectResult descreve a interseção de dois segmentos.
type IntersectResult struct {
	// Status: "cruzam", "paralelos", "colineares" ou "nao se cruzam".
	Status string
	// Point é o ponto de interseção quando Status é "cruzam".
	Point    Point
	HasPoint bool
}

// IntersectSegments classifica e resolve a interseção de dois segmentos.
func IntersectSegments(s1, s2 Segment) IntersectResult {
	p1, p2 := s1.A, s1.B
	p3, p4 := s2.A, s2.B
	d1 := orientation(p3, p4, p1)
	d2 := orientation(p3, p4, p2)
	d3 := orientation(p1, p2, p3)
	d4 := orientation(p1, p2, p4)

	// Colineares: os quatro pontos estão sobre a mesma reta.
	if d1 == 0 && d2 == 0 && d3 == 0 && d4 == 0 {
		// Conta os extremos que caem sobre o outro segmento.
		touches := []Point{}
		same := func(a, b Point) bool {
			return math.Abs(a.X-b.X) < Epsilon && math.Abs(a.Y-b.Y) < Epsilon
		}
		add := func(p Point) {
			for _, q := range touches {
				if same(p, q) {
					return
				}
			}
			touches = append(touches, p)
		}
		if onSegment(p3, p1, p4) {
			add(p1)
		}
		if onSegment(p3, p2, p4) {
			add(p2)
		}
		if onSegment(p1, p3, p2) {
			add(p3)
		}
		if onSegment(p1, p4, p2) {
			add(p4)
		}
		if len(touches) == 1 {
			// Só se tocam num ponto (ponta com ponta).
			return IntersectResult{Status: "cruzam", Point: touches[0], HasPoint: true}
		}
		return IntersectResult{Status: "colineares"}
	}

	// Caso geral: os segmentos se cruzam num único ponto.
	if d1 != d2 && d3 != d4 {
		den := (p1.X-p2.X)*(p3.Y-p4.Y) - (p1.Y-p2.Y)*(p3.X-p4.X)
		x := ((p1.X*p2.Y-p1.Y*p2.X)*(p3.X-p4.X) - (p1.X-p2.X)*(p3.X*p4.Y-p3.Y*p4.X)) / den
		y := ((p1.X*p2.Y-p1.Y*p2.X)*(p3.Y-p4.Y) - (p1.Y-p2.Y)*(p3.X*p4.Y-p3.Y*p4.X)) / den
		return IntersectResult{Status: "cruzam", Point: Point{X: x, Y: y}, HasPoint: true}
	}
	// Casos especiais: um extremo toca o outro segmento.
	if d1 == 0 && onSegment(p3, p1, p4) {
		return IntersectResult{Status: "cruzam", Point: p1, HasPoint: true}
	}
	if d2 == 0 && onSegment(p3, p2, p4) {
		return IntersectResult{Status: "cruzam", Point: p2, HasPoint: true}
	}
	if d3 == 0 && onSegment(p1, p3, p2) {
		return IntersectResult{Status: "cruzam", Point: p3, HasPoint: true}
	}
	if d4 == 0 && onSegment(p1, p4, p2) {
		return IntersectResult{Status: "cruzam", Point: p4, HasPoint: true}
	}
	// Paralelos distintos: as direções são proporcionais.
	dir1 := ToVector(p1, p2)
	dir2 := ToVector(p3, p4)
	if math.Abs(dir1.Cross(dir2)) < Epsilon {
		return IntersectResult{Status: "paralelos"}
	}
	return IntersectResult{Status: "nao se cruzam"}
}

// DistancePointToLine devolve a distância de p à reta que passa por a e b.
func DistancePointToLine(p, a, b Point) float64 {
	ab := ToVector(a, b)
	ap := ToVector(a, p)
	if ab.Length() == 0 {
		return Distance(p, a)
	}
	return math.Abs(ab.Cross(ap)) / ab.Length()
}

// DistancePointToSegment devolve a distância de p ao segmento ab.
func DistancePointToSegment(p, a, b Point) float64 {
	ab := ToVector(a, b)
	ap := ToVector(a, p)
	den := ab.Dot(ab)
	if den == 0 {
		return Distance(p, a)
	}
	t := ap.Dot(ab) / den
	if t < 0 {
		return Distance(p, a)
	}
	if t > 1 {
		return Distance(p, b)
	}
	proj := Point{X: a.X + ab.X*t, Y: a.Y + ab.Y*t}
	return Distance(p, proj)
}

// Polygon é uma lista de vértices em ordem (horária ou anti-horária).
type Polygon []Point

// Area devolve a área do polígono (fórmula do cadarço/shoelace).
func (poly Polygon) Area() float64 {
	n := len(poly)
	if n < 3 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		sum += poly[i].X*poly[j].Y - poly[j].X*poly[i].Y
	}
	return math.Abs(sum) / 2
}

// Perimeter devolve o perímetro do polígono.
func (poly Polygon) Perimeter() float64 {
	n := len(poly)
	if n < 2 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += Distance(poly[i], poly[(i+1)%n])
	}
	return sum
}

// Centroid devolve o centróide (centro de massa) do polígono.
func (poly Polygon) Centroid() Point {
	n := len(poly)
	if n == 0 {
		return Point{}
	}
	if n < 3 {
		return Midpoint(poly[0], poly[n-1])
	}
	cx, cy, crossSum := 0.0, 0.0, 0.0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		cross := poly[i].X*poly[j].Y - poly[j].X*poly[i].Y
		crossSum += cross
		cx += (poly[i].X + poly[j].X) * cross
		cy += (poly[i].Y + poly[j].Y) * cross
	}
	if math.Abs(crossSum) < Epsilon {
		// Polígono degenerado: média dos vértices.
		var sx, sy float64
		for _, p := range poly {
			sx += p.X
			sy += p.Y
		}
		return Point{X: sx / float64(n), Y: sy / float64(n)}
	}
	return Point{X: cx / (3 * crossSum), Y: cy / (3 * crossSum)}
}

// PointInPolygon diz se p está dentro do polígono (ray casting).
// Pontos sobre a borda contam como dentro.
func (poly Polygon) PointInPolygon(p Point) bool {
	n := len(poly)
	if n < 3 {
		return false
	}
	// Sobre a borda?
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		if orientation(poly[i], p, poly[j]) == 0 && onSegment(poly[i], p, poly[j]) {
			return true
		}
	}
	inside := false
	j := n - 1
	for i := 0; i < n; i++ {
		xi, yi := poly[i].X, poly[i].Y
		xj, yj := poly[j].X, poly[j].Y
		if (yi > p.Y) != (yj > p.Y) {
			x := xi + (p.Y-yi)*(xj-xi)/(yj-yi)
			if p.X < x {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

// ConvexHull devolve os vértices do fecho convexo (varredura de
// Graham), em ordem anti-horária, começando no ponto mais baixo.
func ConvexHull(points []Point) []Point {
	// Remove duplicados.
	seen := map[Point]bool{}
	uniq := make([]Point, 0, len(points))
	for _, p := range points {
		if !seen[p] {
			seen[p] = true
			uniq = append(uniq, p)
		}
	}
	if len(uniq) < 3 {
		return uniq
	}
	sort.Slice(uniq, func(i, j int) bool {
		if uniq[i].X != uniq[j].X {
			return uniq[i].X < uniq[j].X
		}
		return uniq[i].Y < uniq[j].Y
	})
	cross := func(o, a, b Point) float64 {
		return (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X)
	}
	lower := []Point{}
	for _, p := range uniq {
		for len(lower) >= 2 && cross(lower[len(lower)-2], lower[len(lower)-1], p) <= Epsilon {
			lower = lower[:len(lower)-1]
		}
		lower = append(lower, p)
	}
	upper := []Point{}
	for i := len(uniq) - 1; i >= 0; i-- {
		p := uniq[i]
		for len(upper) >= 2 && cross(upper[len(upper)-2], upper[len(upper)-1], p) <= Epsilon {
			upper = upper[:len(upper)-1]
		}
		upper = append(upper, p)
	}
	// lower e upper repetem os extremos; junta sem duplicar.
	hull := append(lower[:len(lower)-1], upper[:len(upper)-1]...)
	return hull
}

// Triangle é um triângulo com vértices A, B e C.
type Triangle struct {
	A, B, C Point
}

// Sides devolve os lados a, b, c (a oposto a A, b oposto a B, c oposto a C).
func (t Triangle) Sides() (a, b, c float64) {
	a = Distance(t.B, t.C)
	b = Distance(t.A, t.C)
	c = Distance(t.A, t.B)
	return
}

// Area devolve a área do triângulo.
func (t Triangle) Area() float64 {
	return math.Abs((t.B.X-t.A.X)*(t.C.Y-t.A.Y)-(t.C.X-t.A.X)*(t.B.Y-t.A.Y)) / 2
}

// Perimeter devolve o perímetro do triângulo.
func (t Triangle) Perimeter() float64 {
	a, b, c := t.Sides()
	return a + b + c
}

// Centroid devolve o baricentro do triângulo.
func (t Triangle) Centroid() Point {
	return Point{
		X: (t.A.X + t.B.X + t.C.X) / 3,
		Y: (t.A.Y + t.B.Y + t.C.Y) / 3,
	}
}

// Circumcenter devolve o circuncentro do triângulo.
func (t Triangle) Circumcenter() Point {
	d := 2 * (t.A.X*(t.B.Y-t.C.Y) + t.B.X*(t.C.Y-t.A.Y) + t.C.X*(t.A.Y-t.B.Y))
	if math.Abs(d) < Epsilon {
		return Point{}
	}
	aSq := t.A.X*t.A.X + t.A.Y*t.A.Y
	bSq := t.B.X*t.B.X + t.B.Y*t.B.Y
	cSq := t.C.X*t.C.X + t.C.Y*t.C.Y
	x := (aSq*(t.B.Y-t.C.Y) + bSq*(t.C.Y-t.A.Y) + cSq*(t.A.Y-t.B.Y)) / d
	y := (aSq*(t.C.X-t.B.X) + bSq*(t.A.X-t.C.X) + cSq*(t.B.X-t.A.X)) / d
	return Point{X: x, Y: y}
}

// Circumradius devolve o raio circunscrito do triângulo.
func (t Triangle) Circumradius() float64 {
	a, b, c := t.Sides()
	area := t.Area()
	if area < Epsilon {
		return 0
	}
	return a * b * c / (4 * area)
}

// Incenter devolve o incentro do triângulo.
func (t Triangle) Incenter() Point {
	a, b, c := t.Sides()
	per := a + b + c
	if per == 0 {
		return Point{}
	}
	return Point{
		X: (a*t.A.X + b*t.B.X + c*t.C.X) / per,
		Y: (a*t.A.Y + b*t.B.Y + c*t.C.Y) / per,
	}
}

// Inradius devolve o raio inscrito do triângulo.
func (t Triangle) Inradius() float64 {
	per := t.Perimeter()
	if per == 0 {
		return 0
	}
	return 2 * t.Area() / per
}

// Classify classifica o triângulo, por exemplo
// "escaleno e retângulo" ou "equilátero".
func (t Triangle) Classify() string {
	a, b, c := t.Sides()
	eq := func(x, y float64) bool { return math.Abs(x-y) < 1e-7 }
	sides := "escaleno"
	if eq(a, b) && eq(b, c) {
		sides = "equilátero"
	} else if eq(a, b) || eq(b, c) || eq(a, c) {
		sides = "isósceles"
	}
	// Retângulo? Teorema de Pitágoras com o maior lado como hipotenusa.
	s := []float64{a, b, c}
	sort.Float64s(s)
	right := math.Abs(s[0]*s[0]+s[1]*s[1]-s[2]*s[2]) < 1e-7
	if sides == "equilátero" {
		return sides
	}
	if right {
		return sides + " e retângulo"
	}
	return sides
}

// Circle é um círculo com centro e raio.
type Circle struct {
	Center Point
	R      float64
}

// Area devolve a área do círculo.
func (c Circle) Area() float64 {
	return math.Pi * c.R * c.R
}

// Circumference devolve a circunferência do círculo.
func (c Circle) Circumference() float64 {
	return 2 * math.Pi * c.R
}

// Contains diz se o ponto está dentro do círculo (borda incluída).
func (c Circle) Contains(p Point) bool {
	return Distance(p, c.Center) <= c.R+Epsilon
}

// CircleIntersections devolve os pontos de interseção de dois
// círculos: 0, 1 (tangentes) ou 2 pontos.
func CircleIntersections(c1, c2 Circle) []Point {
	d := Distance(c1.Center, c2.Center)
	if d > c1.R+c2.R+Epsilon || d < math.Abs(c1.R-c2.R)-Epsilon {
		return nil
	}
	if d < Epsilon && math.Abs(c1.R-c2.R) < Epsilon {
		return nil // círculos coincidentes: infinitos pontos
	}
	// Distância do centro de c1 à reta que une as interseções.
	a := (c1.R*c1.R - c2.R*c2.R + d*d) / (2 * d)
	h2 := c1.R*c1.R - a*a
	if h2 < 0 {
		h2 = 0
	}
	h := math.Sqrt(h2)
	mid := Point{
		X: c1.Center.X + a*(c2.Center.X-c1.Center.X)/d,
		Y: c1.Center.Y + a*(c2.Center.Y-c1.Center.Y)/d,
	}
	if h < Epsilon {
		return []Point{mid}
	}
	rx := -(c2.Center.Y - c1.Center.Y) * (h / d)
	ry := -(c2.Center.X - c1.Center.X) * (h / d)
	return []Point{
		{X: mid.X + rx, Y: mid.Y + ry},
		{X: mid.X - rx, Y: mid.Y - ry},
	}
}

// CircleIntersectionArea devolve a área comum a dois círculos.
func CircleIntersectionArea(c1, c2 Circle) float64 {
	d := Distance(c1.Center, c2.Center)
	r, R := c1.R, c2.R
	if r > R {
		r, R = R, r
	}
	if d >= r+R {
		return 0
	}
	if d <= R-r {
		return math.Pi * r * r
	}
	r2, R2, d2 := r*r, R*R, d*d
	part1 := r2 * math.Acos((d2+r2-R2)/(2*d*r))
	part2 := R2 * math.Acos((d2+R2-r2)/(2*d*R))
	part3 := 0.5 * math.Sqrt((-d+r+R)*(d+r-R)*(d-r+R)*(d+r+R))
	return part1 + part2 - part3
}

// Translate devolve o ponto transladado por (dx, dy).
func Translate(p Point, dx, dy float64) Point {
	return Point{X: p.X + dx, Y: p.Y + dy}
}

// Rotate devolve o ponto girado de angleDeg graus (anti-horário)
// em torno do centro.
func Rotate(p Point, angleDeg float64, center Point) Point {
	rad := angleDeg * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	dx, dy := p.X-center.X, p.Y-center.Y
	return Point{
		X: center.X + dx*cos - dy*sin,
		Y: center.Y + dx*sin + dy*cos,
	}
}

// Scale devolve o ponto escalado por factor em relação ao centro.
func Scale(p Point, factor float64, center Point) Point {
	return Point{
		X: center.X + (p.X-center.X)*factor,
		Y: center.Y + (p.Y-center.Y)*factor,
	}
}

// ReflectX devolve o ponto refletido no eixo x (y -> -y).
func ReflectX(p Point) Point {
	return Point{X: p.X, Y: -p.Y}
}

// ReflectY devolve o ponto refletido no eixo y (x -> -x).
func ReflectY(p Point) Point {
	return Point{X: -p.X, Y: p.Y}
}

// ReflectLine devolve o ponto refletido na reta que passa por a e b.
func ReflectLine(p, a, b Point) Point {
	ab := ToVector(a, b)
	ap := ToVector(a, p)
	den := ab.Dot(ab)
	if den == 0 {
		return p
	}
	t := ap.Dot(ab) / den
	proj := Point{X: a.X + ab.X*t, Y: a.Y + ab.Y*t}
	return Point{X: 2*proj.X - p.X, Y: 2*proj.Y - p.Y}
}

// RegularPolygonArea devolve a área de um polígono regular de
// n lados, cada um com comprimento side.
func RegularPolygonArea(n int, side float64) float64 {
	if n < 3 || side <= 0 {
		return 0
	}
	return float64(n) * side * side / (4 * math.Tan(math.Pi/float64(n)))
}

// SVGPlot desenha um SVG simples com os pontos dados, um polígono
// opcional (fechado) e um hull opcional. Serve para a interface web.
func SVGPlot(points []Point, polygon []Point, hull []Point) string {
	const (
		w, h = 420, 320
		pad  = 30.0
	)
	if len(points) == 0 && len(polygon) == 0 {
		return ""
	}
	all := append(append([]Point{}, points...), polygon...)
	all = append(all, hull...)
	minX, maxX := all[0].X, all[0].X
	minY, maxY := all[0].Y, all[0].Y
	for _, p := range all[1:] {
		minX = math.Min(minX, p.X)
		maxX = math.Max(maxX, p.X)
		minY = math.Min(minY, p.Y)
		maxY = math.Max(maxY, p.Y)
	}
	if maxX-minX < 1 {
		maxX = minX + 1
	}
	if maxY-minY < 1 {
		maxY = minY + 1
	}
	scale := math.Min((w-2*pad)/(maxX-minX), (h-2*pad)/(maxY-minY))
	proj := func(p Point) (float64, float64) {
		x := pad + (p.X-minX)*scale
		y := h - pad - (p.Y-minY)*scale
		return x, y
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg viewBox="0 0 %d %d" xmlns="http://www.w3.org/2000/svg" style="width:100%%;max-width:520px;background:#071e26;border-radius:16px">`, w, h))
	b.WriteString(`<rect x="0" y="0" width="420" height="320" fill="#071e26"/>`)
	poly := func(pts []Point, fill, stroke string, sw int) {
		if len(pts) < 2 {
			return
		}
		var sb strings.Builder
		for _, p := range pts {
			x, y := proj(p)
			fmt.Fprintf(&sb, "%.1f,%.1f ", x, y)
		}
		b.WriteString(fmt.Sprintf(`<polygon points="%s" fill="%s" stroke="%s" stroke-width="%d" stroke-linejoin="round"/>`,
			strings.TrimSpace(sb.String()), fill, stroke, sw))
	}
	poly(polygon, "#00add833", "#00ADD8", 2)
	poly(hull, "#ff7a0033", "#FF7A00", 2)
	for _, p := range points {
		x, y := proj(p)
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="5" fill="#00ADD8" stroke="#ffffff" stroke-width="1.5"/>`, x, y))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" fill="#e6f7fb" font-size="11" font-family="monospace">%s</text>`, x+8, y-8, p.String()))
	}
	b.WriteString(`</svg>`)
	return b.String()
}
