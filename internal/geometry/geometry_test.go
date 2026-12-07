package geometry

import (
	"math"
	"testing"
)

func almost(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestDistance(t *testing.T) {
	if d := Distance(Point{0, 0}, Point{3, 4}); !almost(d, 5) {
		t.Errorf("distância (0,0)-(3,4) = %v, quero 5", d)
	}
	if d := Distance(Point{1, 1}, Point{1, 1}); d != 0 {
		t.Errorf("distância de um ponto a si mesmo = %v, quero 0", d)
	}
}

func TestMidpoint(t *testing.T) {
	m := Midpoint(Point{0, 0}, Point{4, 6})
	if !almost(m.X, 2) || !almost(m.Y, 3) {
		t.Errorf("ponto médio = %v, quero (2, 3)", m)
	}
}

func TestVector(t *testing.T) {
	v := Vector{3, 4}
	if !almost(v.Length(), 5) {
		t.Errorf("comprimento = %v, quero 5", v.Length())
	}
	w := Vector{1, 0}
	if !almost(v.Dot(w), 3) {
		t.Errorf("produto escalar = %v, quero 3", v.Dot(w))
	}
	if !almost(v.Cross(w), -4) {
		t.Errorf("produto vetorial = %v, quero -4", v.Cross(w))
	}
	angle := Vector{1, 0}.Angle(Vector{0, 1})
	if !almost(angle, 90) {
		t.Errorf("ângulo = %v, quero 90", angle)
	}
	p := Vector{3, 4}.Projection(Vector{1, 0})
	if !almost(p.X, 3) || !almost(p.Y, 0) {
		t.Errorf("projeção = %v, quero (3, 0)", p)
	}
}

func TestSegmentsIntersect(t *testing.T) {
	cross := IntersectSegments(
		Segment{Point{0, 0}, Point{2, 2}},
		Segment{Point{0, 2}, Point{2, 0}},
	)
	if cross.Status != "cruzam" || !cross.HasPoint || !almost(cross.Point.X, 1) || !almost(cross.Point.Y, 1) {
		t.Errorf("cruzamento = %+v, quero (1, 1)", cross)
	}
	par := IntersectSegments(
		Segment{Point{0, 0}, Point{2, 0}},
		Segment{Point{0, 1}, Point{2, 1}},
	)
	if par.Status != "paralelos" {
		t.Errorf("paralelos = %q, quero paralelos", par.Status)
	}
	col := IntersectSegments(
		Segment{Point{0, 0}, Point{2, 0}},
		Segment{Point{1, 0}, Point{3, 0}},
	)
	if col.Status != "colineares" {
		t.Errorf("colineares = %q, quero colineares", col.Status)
	}
	no := IntersectSegments(
		Segment{Point{0, 0}, Point{1, 0}},
		Segment{Point{0, 2}, Point{1, 2}},
	)
	if no.Status != "paralelos" {
		t.Errorf("sem cruzamento = %q, quero paralelos", no.Status)
	}
	apart := IntersectSegments(
		Segment{Point{0, 0}, Point{1, 1}},
		Segment{Point{2, 0}, Point{2, 2}},
	)
	if apart.Status != "nao se cruzam" {
		t.Errorf("apartados = %q, quero nao se cruzam", apart.Status)
	}
}

func TestDistancePointToLineAndSegment(t *testing.T) {
	if d := DistancePointToLine(Point{1, 2}, Point{0, 0}, Point{4, 0}); !almost(d, 2) {
		t.Errorf("distância ponto-reta = %v, quero 2", d)
	}
	if d := DistancePointToSegment(Point{5, 1}, Point{0, 0}, Point{4, 0}); !almost(d, math.Sqrt(2)) {
		t.Errorf("distância ponto-segmento = %v, quero √2", d)
	}
	if d := DistancePointToSegment(Point{2, 3}, Point{0, 0}, Point{4, 0}); !almost(d, 3) {
		t.Errorf("distância ponto-segmento = %v, quero 3", d)
	}
}

func TestPolygon(t *testing.T) {
	square := Polygon{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	if a := square.Area(); !almost(a, 16) {
		t.Errorf("área do quadrado = %v, quero 16", a)
	}
	if p := square.Perimeter(); !almost(p, 16) {
		t.Errorf("perímetro do quadrado = %v, quero 16", p)
	}
	c := square.Centroid()
	if !almost(c.X, 2) || !almost(c.Y, 2) {
		t.Errorf("centróide = %v, quero (2, 2)", c)
	}
	if !square.PointInPolygon(Point{1, 1}) {
		t.Error("ponto (1,1) deveria estar dentro do quadrado")
	}
	if square.PointInPolygon(Point{5, 5}) {
		t.Error("ponto (5,5) não deveria estar dentro do quadrado")
	}
	if !square.PointInPolygon(Point{4, 2}) {
		t.Error("ponto (4,2) na borda deveria contar como dentro")
	}
	tri := Polygon{{0, 0}, {4, 0}, {0, 3}}
	if a := tri.Area(); !almost(a, 6) {
		t.Errorf("área do triângulo = %v, quero 6", a)
	}
}

func TestConvexHull(t *testing.T) {
	hull := ConvexHull([]Point{{0, 0}, {1, 1}, {2, 0}, {1, 2}})
	if len(hull) != 3 {
		t.Fatalf("hull tem %d vértices, quero 3: %v", len(hull), hull)
	}
	want := map[Point]bool{{0, 0}: true, {2, 0}: true, {1, 2}: true}
	for _, p := range hull {
		if !want[p] {
			t.Errorf("vértice inesperado no hull: %v", p)
		}
	}
	hull2 := ConvexHull([]Point{{0, 0}, {0, 2}, {2, 2}, {2, 0}, {1, 1}})
	if len(hull2) != 4 {
		t.Errorf("hull do quadrado com ponto interno tem %d vértices, quero 4", len(hull2))
	}
}

func TestTriangle(t *testing.T) {
	tr := Triangle{Point{0, 0}, Point{4, 0}, Point{0, 3}}
	if a := tr.Area(); !almost(a, 6) {
		t.Errorf("área = %v, quero 6", a)
	}
	if p := tr.Perimeter(); !almost(p, 12) {
		t.Errorf("perímetro = %v, quero 12", p)
	}
	g := tr.Centroid()
	if !almost(g.X, 4.0/3) || !almost(g.Y, 1) {
		t.Errorf("baricentro = %v, quero (1.333..., 1)", g)
	}
	o := tr.Circumcenter()
	if !almost(o.X, 2) || !almost(o.Y, 1.5) {
		t.Errorf("circuncentro = %v, quero (2, 1.5)", o)
	}
	if r := tr.Circumradius(); !almost(r, 2.5) {
		t.Errorf("raio circunscrito = %v, quero 2.5", r)
	}
	i := tr.Incenter()
	if !almost(i.X, 1) || !almost(i.Y, 1) {
		t.Errorf("incentro = %v, quero (1, 1)", i)
	}
	if r := tr.Inradius(); !almost(r, 1) {
		t.Errorf("raio inscrito = %v, quero 1", r)
	}
	if c := tr.Classify(); c != "escaleno e retângulo" {
		t.Errorf("classificação = %q, quero escaleno e retângulo", c)
	}
	eq := Triangle{Point{0, 0}, Point{2, 0}, Point{1, math.Sqrt(3)}}
	if c := eq.Classify(); c != "equilátero" {
		t.Errorf("classificação = %q, quero equilátero", c)
	}
	iso := Triangle{Point{0, 0}, Point{4, 0}, Point{2, 3}}
	if c := iso.Classify(); c != "isósceles" {
		t.Errorf("classificação = %q, quero isósceles", c)
	}
}

func TestCircle(t *testing.T) {
	c := Circle{Center: Point{0, 0}, R: 5}
	if a := c.Area(); !almost(a, 78.53981633974483) {
		t.Errorf("área do círculo = %v, quero 25π", a)
	}
	if p := c.Circumference(); !almost(p, 31.41592653589793) {
		t.Errorf("circunferência = %v, quero 10π", p)
	}
	if !c.Contains(Point{3, 4}) {
		t.Error("ponto (3,4) na borda deveria estar dentro do círculo")
	}
	if c.Contains(Point{4, 4}) {
		t.Error("ponto (4,4) não deveria estar dentro do círculo r=5")
	}
	inter := CircleIntersections(
		Circle{Point{0, 0}, 5},
		Circle{Point{6, 0}, 5},
	)
	if len(inter) != 2 {
		t.Fatalf("interseção de círculos = %v, quero 2 pontos", inter)
	}
	if !almost(inter[0].X, 3) || !almost(math.Abs(inter[0].Y), 4) {
		t.Errorf("primeiro ponto de interseção = %v, quero (3, ±4)", inter[0])
	}
	tangent := CircleIntersections(
		Circle{Point{0, 0}, 5},
		Circle{Point{10, 0}, 5},
	)
	if len(tangent) != 1 || !almost(tangent[0].X, 5) {
		t.Errorf("círculos tangentes = %v, quero 1 ponto (5, 0)", tangent)
	}
	apart := CircleIntersections(
		Circle{Point{0, 0}, 5},
		Circle{Point{20, 0}, 5},
	)
	if len(apart) != 0 {
		t.Errorf("círculos separados = %v, quero 0 pontos", apart)
	}
	area := CircleIntersectionArea(Circle{Point{0, 0}, 5}, Circle{Point{6, 0}, 5})
	if !almost(area, 22.36476090008061) {
		t.Errorf("área de interseção = %v, quero ~22.3648", area)
	}
	if a := CircleIntersectionArea(Circle{Point{0, 0}, 5}, Circle{Point{0, 0}, 3}); !almost(a, math.Pi*9) {
		t.Errorf("círculo dentro do outro: área = %v, quero 9π", a)
	}
}

func TestTransforms(t *testing.T) {
	p := Translate(Point{1, 2}, 3, 4)
	if !almost(p.X, 4) || !almost(p.Y, 6) {
		t.Errorf("translação = %v, quero (4, 6)", p)
	}
	r := Rotate(Point{1, 0}, 90, Point{0, 0})
	if !almost(r.X, 0) || !almost(r.Y, 1) {
		t.Errorf("rotação 90° = %v, quero (0, 1)", r)
	}
	r2 := Rotate(Point{2, 0}, 180, Point{1, 0})
	if !almost(r2.X, 0) || !almost(r2.Y, 0) {
		t.Errorf("rotação 180° em torno de (1,0) = %v, quero (0, 0)", r2)
	}
	s := Scale(Point{2, 3}, 2, Point{0, 0})
	if !almost(s.X, 4) || !almost(s.Y, 6) {
		t.Errorf("escala = %v, quero (4, 6)", s)
	}
	rx := ReflectX(Point{3, 4})
	if !almost(rx.X, 3) || !almost(rx.Y, -4) {
		t.Errorf("reflexão no eixo x = %v, quero (3, -4)", rx)
	}
	ry := ReflectY(Point{3, 4})
	if !almost(ry.X, -3) || !almost(ry.Y, 4) {
		t.Errorf("reflexão no eixo y = %v, quero (-3, 4)", ry)
	}
	rl := ReflectLine(Point{2, 0}, Point{0, 0}, Point{1, 1})
	if !almost(rl.X, 0) || !almost(rl.Y, 2) {
		t.Errorf("reflexão na reta y=x = %v, quero (0, 2)", rl)
	}
}

func TestRegularPolygonArea(t *testing.T) {
	// Hexágono regular de lado 2: área = 6√3 ≈ 10.3923
	if a := RegularPolygonArea(6, 2); !almost(a, 10.392304845413264) {
		t.Errorf("área do hexágono = %v, quero 6√3", a)
	}
	// Quadrado de lado 2: área 4
	if a := RegularPolygonArea(4, 2); !almost(a, 4) {
		t.Errorf("área do quadrado regular = %v, quero 4", a)
	}
}

func TestSegmentsTouchAtEndpoint(t *testing.T) {
	touch := IntersectSegments(
		Segment{Point{0, 0}, Point{1, 0}},
		Segment{Point{1, 0}, Point{2, 0}},
	)
	if touch.Status != "cruzam" || !touch.HasPoint || !almost(touch.Point.X, 1) {
		t.Errorf("ponta com ponta = %+v, quero cruzam em (1, 0)", touch)
	}
}

func TestPolygonConcave(t *testing.T) {
	// Polígono em L: o ponto (3,3) fica fora, no "vazio" do L.
	l := Polygon{{0, 0}, {4, 0}, {4, 2}, {2, 2}, {2, 4}, {0, 4}}
	if l.PointInPolygon(Point{3, 3}) {
		t.Error("ponto (3,3) não deveria estar dentro do L")
	}
	if !l.PointInPolygon(Point{1, 3}) {
		t.Error("ponto (1,3) deveria estar dentro do L")
	}
	if a := l.Area(); !almost(a, 12) {
		t.Errorf("área do L = %v, quero 12", a)
	}
}

func TestCircleContained(t *testing.T) {
	// Um círculo dentro do outro: interseção é o menor.
	area := CircleIntersectionArea(Circle{Point{0, 0}, 5}, Circle{Point{1, 0}, 2})
	if !almost(area, math.Pi*4) {
		t.Errorf("área do círculo contido = %v, quero 4π", area)
	}
	inter := CircleIntersections(Circle{Point{0, 0}, 5}, Circle{Point{1, 0}, 2})
	if len(inter) != 0 {
		t.Errorf("círculo contido não tem interseção, obtive %v", inter)
	}
}

func TestFormat(t *testing.T) {
	if s := Format(5); s != "5" {
		t.Errorf("Format(5) = %q, quero 5", s)
	}
	if s := Format(78.53981633974483); s != "78.5398163397" {
		t.Errorf("Format(25π) = %q, quero 78.5398163397", s)
	}
	if s := Format(0.00000000001); s != "0" {
		t.Errorf("Format(tiny) = %q, quero 0", s)
	}
	if s := Format(1.5); s != "1.5" {
		t.Errorf("Format(1.5) = %q, quero 1.5", s)
	}
}

func TestSVGPlot(t *testing.T) {
	svg := SVGPlot([]Point{{0, 0}, {1, 1}}, nil, nil)
	if svg == "" || len(svg) < 100 {
		t.Error("SVG vazio ou curto demais")
	}
	if SVGPlot(nil, nil, nil) != "" {
		t.Error("SVG sem pontos deveria ser vazio")
	}
}
