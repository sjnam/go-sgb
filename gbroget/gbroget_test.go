//line gbroget.gw:228
package gbroget

import (
	"slices"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbroget.gw:241
func must(n, minDistance, prob, seed int64) *gbgraph.Graph {
	g, err := Roget(n, minDistance, prob, seed, "../data")
	if err != nil {
		panic(err)
	}
	return g
}

func category(g *gbgraph.Graph, name string) *gbgraph.Vertex {
	for v := range g.AllVertices() {
		if v.Name == name {
			return v
		}
	}
	return nil
}

func references(v *gbgraph.Vertex) (list []int64) {
	for a := range v.AllArcs() {
		list = append(list, a.Tip.U.I)
	}
	slices.Sort(list)
	return
}

//line gbroget.gw:267
func TestAscent(t *testing.T) {
	g := must(0, 0, 0, 0)
	if g.N != 1022 || g.ID != "roget(1022,0,0,0)" {
		t.Errorf("%s has %d vertices", g.ID, g.N)
	}
	v := category(g, "ascent")
	if v.U.I != 312 || !slices.Equal(references(v), []int64{224, 313, 316}) {
		t.Errorf("category %d is related to %v", v.U.I, references(v))
	}
	for _, d := range []int64{2, 3} {
		v = category(must(0, d, 0, 0), "ascent")
		if !slices.Equal(references(v), []int64{224, 316}) {
			t.Errorf("category 312 is related to %v when the minimum distance is %d",
				references(v), d)
		}
	}
}

//line gbroget.gw:291
func TestDistances(t *testing.T) {
	g := must(0, 0, 0, 0)
	count := make(map[int64]int64)
	silent := 0
	for v := range g.AllVertices() {
		if v.Arcs == nil {
			silent++
		}
		for _, j := range references(v) {
			count[max(j-v.U.I, v.U.I-j)]++
		}
	}
	if g.M != 5075 || count[0] != 1 || count[1] != 887 || count[2] != 364 || silent != 25 {
		t.Errorf("of %d arcs, %d+%d+%d are short; %d categories have none",
			g.M, count[0], count[1], count[2], silent)
	}
	if v := category(g, "pungency"); !slices.Contains(references(v), v.U.I) {
		t.Error("pungency doesn't refer to itself")
	}
	if h := must(0, 3, 0, 0); h.M != 5075-1-887-364 {
		t.Errorf("%s has %d arcs", h.ID, h.M)
	}
}

//line gbroget.gw:318
func TestProbability(t *testing.T) {
	g, h := must(1000, 3, 0, 50), must(1000, 3, 32768, 50)
	for i := range g.Vertices[:1000] {
		u, v := &g.Vertices[i], &h.Vertices[i]
		if u.Name != v.Name || u.U.I != v.U.I {
			t.Errorf("vertex %d is either %s or %s", i, u.Name, v.Name)
		}
		all := references(u)
		for _, j := range references(v) {
			if !slices.Contains(all, j) {
				t.Errorf("%s doesn't refer to category %d", v.Name, j)
			}
		}
	}
	if h.M < g.M*2/5 || h.M > g.M*3/5 {
		t.Errorf("%d of %d arcs survived", h.M, g.M)
	}
}

//line gbroget.gw:342
func TestThought(t *testing.T) {
	g := must(1000, 3, 1009, 1009)
	v := &g.Vertices[40]
	if g.M != 3573 || v.Name != "thought" || v.U.I != 461 {
		t.Errorf("%s has %d arcs, and vertex 40 is %s", g.ID, g.M, v.Name)
	}
	var tips []string
	for a := range v.AllArcs() {
		tips = append(tips, a.Tip.Name)
	}
	if !slices.Equal(tips, []string{"imagination", "memory", "inquiry",
		"inattention", "attention"}) {
		t.Errorf("thought leads to %v", tips)
	}
}
