//line gbdijk.gw:479
package gbdijk

import (
	"strings"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

func buildGraph() *gbgraph.Graph {
	g := gbgraph.NewGraph(5)
	for i := range g.Vertices[:5] {
		g.Vertices[i].Name = string(rune('a' + i))
	}
	v := func(i int) *gbgraph.Vertex { return &g.Vertices[i] }
	g.NewArc(v(0), v(1), 4)
	g.NewArc(v(0), v(2), 1)
	g.NewArc(v(2), v(1), 2)
	g.NewArc(v(1), v(3), 1)
	g.NewArc(v(2), v(3), 5)
	return g
}

//line gbdijk.gw:505
func TestShortestPath(t *testing.T) {
	for _, pq := range []struct {
		name string
		make func() PriorityQueue
	}{
		{"dlist", NewDList},
		{"list128", NewList128},
	} {
		g := buildGraph()
		d := Dijkstra(&g.Vertices[0], &g.Vertices[3], g, nil, pq.make(), nil)
		if d != 4 {
			t.Errorf("%s: The distance is %d, not 4", pq.name, d)
		}
	}
}

//line gbdijk.gw:525
func TestHeuristic(t *testing.T) {
	g := buildGraph()
	hval := map[string]int64{"a": 2, "b": 1, "c": 1, "d": 0, "e": 0}
	hh := func(v *gbgraph.Vertex) int64 { return hval[v.Name] }
	d := Dijkstra(&g.Vertices[0], &g.Vertices[3], g, hh, NewList128(), nil)
	if d != 4 {
		t.Errorf("With a heuristic, the distance is %d, not 4", d)
	}
}

//line gbdijk.gw:536
func TestUnreachable(t *testing.T) {
	g := buildGraph()
	if d := Dijkstra(&g.Vertices[0], &g.Vertices[4], g, nil, nil, nil); d != -1 {
		t.Errorf("The distance is %d, not -1", d)
	}
}

//line gbdijk.gw:547
func TestPrintResult(t *testing.T) {
	g := buildGraph()
	Dijkstra(&g.Vertices[0], &g.Vertices[3], g, nil, nil, nil)
	var b strings.Builder
	PrintResult(&g.Vertices[3], &b)
	want := "         0 a\n         1 c\n         3 b\n         4 d\n"
	if b.String() != want {
		t.Errorf("The printed path is\n%q\nnot\n%q", b.String(), want)
	}
	if g.Vertices[0].Y.V != &g.Vertices[0] {
		t.Errorf("The backlink of a doesn't point to itself anymore")
	}
}
