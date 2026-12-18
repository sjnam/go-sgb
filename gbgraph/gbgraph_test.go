//line gbgraph.gw:723
package gbgraph

import (
	"strings"
	"testing"
)

func TestGraph(t *testing.T) {
	g := NewGraph(2)
	u, v := &g.Vertices[0], &g.Vertices[1]
	u.Name = "vertex 0"
	v.Name = "vertex 1"
	g.NewEdge(v, u, -1)
	g.NewEdge(u, u, 1)
	g.NewArc(v, u, -1)
	if int64(v.Name[7])+g.N != int64(v.Arcs.Next.Tip.Name[7])+g.M-2 {
		t.Fatal("Sorry, the graph data structures aren't working yet.")
	}
}

//line gbgraph.gw:749
func TestPartner(t *testing.T) {
	g := NewGraph(2)
	u, v := &g.Vertices[0], &g.Vertices[1]
	g.NewEdge(u, v, 3)
	g.NewArc(u, v, 4)
	if a := u.Arcs; a.Partner != nil {
		t.Fatal("A single arc has a partner!")
	}
	e := u.Arcs.Next // the arc from |u| that belongs to the edge
	if e.Partner == nil || e.Partner.Partner != e ||
		e.Partner.Tip != u || e.Partner != v.Arcs {
		t.Fatal("The two arcs of an edge aren't partners!")
	}
	if e.Len != 3 || e.Partner.Len != 3 || g.M != 3 {
		t.Fatal("The lengths or the number of arcs are wrong!")
	}
	g.NewEdge(v, v, 7) // a loop
	if s := v.Arcs; s.Tip != v || s.Next != s.Partner || s.Next.Tip != v {
		t.Fatal("A loop isn't represented as it was in C!")
	}
}

//line gbgraph.gw:776
func TestMixedArcAndEdge(t *testing.T) {
	g := NewGraph(4)
	v := func(i int) *Vertex { return &g.Vertices[i] }
	g.NewArc(v(0), v(1), 1) // now the number of arcs is odd
	g.NewEdge(v(1), v(2), 2)
	g.NewEdge(v(2), v(3), 3)
	g.NewArc(v(3), v(0), 4)
	g.NewEdge(v(0), v(2), 5)
	edges := 0
	for i := 0; i < 4; i++ {
		for a := range v(i).AllArcs() {
			if a.Partner == nil {
				continue // this arc was made by |NewArc|
			}
			edges++

//line gbgraph.gw:800
			if a.Partner.Partner != a {
				t.Fatalf("The partner of an arc's partner is somebody else!")
			}
			if a.Partner.Len != a.Len {
				t.Errorf("Partners have different lengths: %d, %d", a.Len, a.Partner.Len)
			}
			if a.Partner.Tip != v(i) {
				t.Errorf("The partner doesn't point back to where we came from")
			}

//line gbgraph.gw:792
		}
	}
	if edges != 6 { // three edges make six arcs
		t.Errorf("%d arcs have partners, not 6", edges)
	}
}

//line gbgraph.gw:815
func TestCompoundID(t *testing.T) {
	g, a, b := NewGraph(1), NewGraph(1), NewGraph(1)
	g.MakeDoubleCompoundID("f(", a, ",", b, ")")
	if g.ID != "f(gb_new_graph(1),gb_new_graph(1))" {
		t.Errorf("The short ID is %q", g.ID)
	}
	b.ID = strings.Repeat("x", 160)
	g.MakeDoubleCompoundID("f(", a, ",", b, ")")
	if want := "f(gb_new_graph(1)...)," + b.ID[:74] + "...))"; g.ID != want {
		t.Errorf("The double ID is %q", g.ID)
	}
	g.MakeCompoundID("f(", b, ")")
	if want := "f(" + b.ID[:153] + "...))"; g.ID != want || len(want) != 160 {
		t.Errorf("The single ID is %q", g.ID)
	}
}

//line gbgraph.gw:836
func TestHashAndIndex(t *testing.T) {
	g := NewGraph(5)
	names := []string{"aargh", "abaca", "abaci", "aback", "abaft"}
	for i := range g.Vertices[:g.N] {
		g.Vertices[i].Name = names[i]
	}
	g.HashSetup()
	if g.UtilTypes[:2] != "VV" || g.UtilTypes[2:] != "ZZZZZZZZZZZZ" {
		t.Fatalf("UtilTypes wasn't updated properly (%s)", g.UtilTypes)
	}
	for i, s := range names {
		v := g.HashLookup(s)
		if v == nil {
			t.Fatalf("I can't find %s", s)
		}
		if g.Index(v) != int64(i) {
			t.Fatalf("The index of %s is %d", s, g.Index(v))
		}
	}
	if g.HashLookup("zzzzz") != nil {
		t.Fatal("I found a name that isn't there")
	}
}

//line gbgraph.gw:865
func TestIterators(t *testing.T) {
	g := NewGraph(3)
	u := &g.Vertices[0]
	g.NewEdge(u, &g.Vertices[1], 1)
	g.NewArc(u, &g.Vertices[2], 2)
	var got []int64
	for x := range g.AllVertices() {
		got = append(got, g.Index(x))
	}
	if len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 2 {
		t.Fatalf("AllVertices produced %v", got)
	}

//line gbgraph.gw:881
	n := 0
	for range u.AllArcs() {
		n++
	}
	if n != 2 {
		t.Fatalf("AllArcs produced %d arcs, not 2", n)
	}
	n = 0
	for range u.AllArcs() {
		n++
		break
	}
	if n != 1 {
		t.Fatal("AllArcs didn't respect the break")
	}

//line gbgraph.gw:878
}
