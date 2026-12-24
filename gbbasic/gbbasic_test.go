//line gbbasic.gw:2576
package gbbasic

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbbasic.gw:2594
func must(g *Graph, err error) *Graph {
	if err != nil {
		panic(err)
	}
	return g
}

func tips(v *Vertex) string {
	var s []string
	for a := range v.AllArcs() {
		s = append(s, a.Tip.Name)
	}
	slices.Sort(s)
	return strings.Join(s, " ")
}

func find(t *testing.T, g *Graph, name string) *Vertex {
	t.Helper()
	for v := range g.AllVertices() {
		if v.Name == name {
			return v
		}
	}
	t.Fatalf("%s has no vertex %q", g.ID, name)
	return nil
}

//line gbbasic.gw:2624
func distances(v *Vertex) map[*Vertex]int64 {
	d := map[*Vertex]int64{v: 0}
	for q := []*Vertex{v}; len(q) > 0; q = q[1:] {
		for a := range q[0].AllArcs() {
			if _, seen := d[a.Tip]; !seen {
				d[a.Tip] = d[q[0]] + 1
				q = append(q, a.Tip)
			}
		}
	}
	return d
}

//line gbbasic.gw:2912
func arcs(g *Graph) string {
	var s []string
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			s = append(s, fmt.Sprintf("%s-%s:%d", v.Name, a.Tip.Name, a.Len))
		}
	}
	return strings.Join(s, " ")
}

//line gbbasic.gw:2641
func TestSizes(t *testing.T) {
	for _, c := range []struct {
		g    *Graph
		n, m int64
	}{

//line gbbasic.gw:2656
		{must(Complete(5)), 5, 20},
		{must(Transitive(5)), 5, 10},
		{must(Empty(5)), 5, 0},
		{must(Circuit(5)), 5, 10},
		{must(Cycle(5)), 5, 5},
		{must(Board(2, 3, 5, -7, 1, 0, false)), 1800, 15960},
		{must(Board(0, 0, 0, 0, 5, 0, false)), 64, 336},
		{must(Board(1, 0, 0, 0, 1, 1, true)), 1, 1},
		{must(Board(8, 8, 0, 0, -1, 0, false)), 64, 64 * 14},
		{must(Simplex(3, 0, 0, 0, 0, 0, false)), 10, 36},
		{must(Simplex(6, 4, 4, 4, 0, 0, false)), 19, 84},
		{must(Simplex(20, 10, 20, 10, 0, 0, false)), 121, 640},
		{must(Simplex(3, 5, 0, 0, 0, 0, false)), 1, 0},
		{must(Petersen()), 10, 30},
		{must(AllPerms(4, false)), 24, 72},
		{must(AllParts(5, false)), 7, 18},
		{must(AllTrees(3, false)), 5, 10},
		{must(BiComplete(2, 3, false)), 5, 12},
		{must(BiComplete(2, 3, true)), 5, 6},
		{must(Wheel(5, 1, false)), 6, 20},
		{must(Wheel(5, 2, true)), 7, 15},

//line gbbasic.gw:2647
	} {
		if c.g.N != c.n || c.g.M != c.m {
			t.Errorf("%s has %d vertices and %d arcs, not %d and %d",
				c.g.ID, c.g.N, c.g.M, c.n, c.m)
		}
	}
}

//line gbbasic.gw:2681
func TestPanicCodes(t *testing.T) {
	var none *Graph
	arc := gbgraph.NewGraph(2)
	arc.NewArc(&arc.Vertices[0], &arc.Vertices[1], 1)
	for k, c := range []struct {
		err  func() (*Graph, error)
		want error
	}{

//line gbbasic.gw:2698
		{func() (*Graph, error) { return Board(1, -92, 0, 0, 1, 0, false) }, gbgraph.BadSpecs},
		{func() (*Graph, error) { return Complete(maxNNN + 1) }, gbgraph.VeryBadSpecs},
		{func() (*Graph, error) { return Simplex(-1, 1, 1, 0, 0, 0, false) }, gbgraph.NoRoom + 1},
		{func() (*Graph, error) { return Simplex(50, -40, 0, 0, 0, 0, false) }, gbgraph.VeryBadSpecs},
		{func() (*Graph, error) { return Perms(5000, 3, 0, 0, 0, 1, false) }, gbgraph.BadSpecs},
		{func() (*Graph, error) { return Perms(2, 4095, 0, 0, 0, 1, false) }, gbgraph.BadSpecs + 1},
		{func() (*Graph, error) { return AllParts(0, false) }, gbgraph.BadSpecs},
		{func() (*Graph, error) { return AllParts(92, false) }, gbgraph.BadSpecs},
		{func() (*Graph, error) { return Binary(20, 6, false) }, gbgraph.BadSpecs + 1},
		{func() (*Graph, error) { return AllTrees(31, false) }, gbgraph.VeryBadSpecs},
		{func() (*Graph, error) { return Complement(none, false, false, false) }, gbgraph.MissingOperand},
		{func() (*Graph, error) { return Lines(arc, false) }, gbgraph.InvalidOperand},

//line gbbasic.gw:2690
	} {
		if g, err := c.err(); g != nil || err != c.want {
			t.Errorf("case %d: error %v, not %v", k, err, c.want)
		}
	}
}

//line gbbasic.gw:2715
func TestBoard(t *testing.T) {
	king := must(Gunion(must(Board(8, 8, 0, 0, 1, 0, false)),
		must(Board(8, 8, 0, 0, 2, 0, false)), false, false))
	if s := tips(find(t, king, "0.0")); s != "0.1 1.0 1.1" {
		t.Error("a king in the corner can go to", s)
	}
	knight := must(Board(8, 8, 0, 0, 5, 0, false))
	if s := tips(find(t, knight, "3.1")); s != "1.0 1.2 2.3 4.3 5.0 5.2" {
		t.Error("a knight on 3.1 can go to", s)
	}
	if v := find(t, knight, "3.1"); v.X.I != 3 || v.Y.I != 1 || v != &knight.Vertices[3*8+1] {
		t.Error("vertex 3.1 is misplaced")
	}
	rook := must(Board(8, 8, 0, 0, -1, 0, false))
	for a := range rook.Vertices[0].AllArcs() {
		if a.Len != a.Tip.X.I+a.Tip.Y.I {
			t.Errorf("a rook goes from 0.0 to %s in %d steps", a.Tip.Name, a.Len)
		}
	}
}

//line gbbasic.gw:2739
func TestSimplex(t *testing.T) {
	g := must(Simplex(3, -2, 0, 0, 0, 0, false))
	if s := tips(find(t, g, "1.1.1")); s != "0.1.2 0.2.1 1.0.2 1.2.0 2.0.1 2.1.0" {
		t.Error("1.1.1 is adjacent to", s)
	}
	if s := tips(find(t, g, "0.0.3")); s != "0.1.2 1.0.2" {
		t.Error("0.0.3 is adjacent to", s)
	}
}

//line gbbasic.gw:2750
func TestSubsets(t *testing.T) {
	for _, sizeBits := range []uint64{3, 2} {
		g := must(Subsets(3, 2, 2, 2, 0, 0, sizeBits, false))
		if s := tips(find(t, g, "2.1.0")); g.N != 7 || s != "0.1.2 0.2.1 1.0.2" {
			t.Errorf("sizeBits=%d: {0,0,1} is adjacent to %s", sizeBits, s)
		}
	}
	g := must(Subsets(3, 2, 2, 2, 0, 0, 1<<3, false))
	for v := range g.AllVertices() {
		if s := tips(v); s != v.Name+" "+v.Name {
			t.Errorf("%s is adjacent to %s", v.Name, s)
		}
	}

//line gbbasic.gw:2770
	petersen := must(Petersen())
	for v := range petersen.AllVertices() {
		var count [3]int
		for _, d := range distances(v) {
			count[min(d, 2)]++
		}
		if count != [3]int{1, 3, 6} {
			t.Errorf("the Petersen graph is not itself near %s: %v", v.Name, count)
		}
	}

//line gbbasic.gw:2764
}

//line gbbasic.gw:2785
func TestPerms(t *testing.T) {
	g := must(Perms(2, 1, 1, 0, 0, 0, false))
	var names []string
	for v := range g.AllVertices() {
		names = append(names, v.Name)
	}
	slices.Sort(names)
	if s := strings.Join(names, " "); s !=
		"0012 0021 0102 0120 0201 0210 1002 1020 1200 2001 2010 2100" {
		t.Error("the permutations are", s)
	}
	if s := tips(&g.Vertices[0]); g.Vertices[0].Name != "0012" || s != "0021 0102" {
		t.Error("0012 is adjacent to", s)
	}
	for v, d := range distances(&g.Vertices[0]) /*line gbbasic.gw:2806*/ {
//line gbbasic.gw:2807
		for i := range v.Name {
			for j := range i {
				if v.Name[j] > v.Name[i] {
					d--
				}
			}
		}
		if d != 0 {
			t.Errorf("%s has the wrong distance from 0012", v.Name)
		}
	} /*line gbbasic.gw:2799*/
//line gbbasic.gw:2800
	if h := must(Perms(1, 2, 3, 4, -8, 1, true)); h.Vertices[0].Name != "011222333345566677778" {
		t.Error("the tricky multiset is", h.Vertices[0].Name)
	}
}

//line gbbasic.gw:2820
func TestParts(t *testing.T) {
	g := must(AllParts(5, true))
	for _, c := range [][2]string{
		{"5", "3+2 4+1"},
		{"4+1", "2+2+1 3+1+1"},
		{"3+2", "2+2+1 3+1+1"},
		{"2+1+1+1", "1+1+1+1+1"},
	} {
		if s := tips(find(t, g, c[0])); s != c[1] {
			t.Errorf("%s goes to %s, not %s", c[0], s, c[1])
		}
	}
	if n := must(Parts(5, 0, 3, false)).N; n != 5 {
		t.Error("the number of partitions with parts at most 3 is", n)
	}
	if n := must(Parts(5, 3, 0, false)).N; n != 5 {
		t.Error("the number of partitions with at most 3 parts is", n)
	}
}

//line gbbasic.gw:2843
func TestBinary(t *testing.T) {
	for n, catalan := range []int64{1, 1, 2, 5, 14, 42, 132, 429} {
		g := must(AllTrees(int64(n), false))
		if g.N != catalan || n > 0 && g.M != catalan*int64(n-1) {
			t.Errorf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
		}
	}
	g := must(AllTrees(3, false))
	for i, name := range []string{".x.x.xx", ".x..xxx", "..xx.xx", "..x.xxx", "...xxxx"} {
		if v := &g.Vertices[i]; v.Name != name || strings.Count(tips(v), " ") != 1 {
			t.Errorf("tree %d is %s, adjacent to %s", i, v.Name, tips(v))
		}
	}
}

//line gbbasic.gw:2861
func TestComplement(t *testing.T) {
	g := must(Petersen())
	h := must(Complement(g, false, false, false))
	if h.M != 10*9-g.M {
		t.Errorf("%s has %d arcs", h.ID, h.M)
	}
	for v := range h.AllVertices() {
		last := h.N
		for a := range v.AllArcs() {
			if h.Index(a.Tip) >= last {
				t.Errorf("the neighbors of %s are out of order", v.Name)
			}
			last = h.Index(a.Tip)
		}
	}
	h = must(Complement(g, true, true, true))
	for i := range g.Vertices[:g.N] {
		if s := tips(&h.Vertices[i]); s != tips(&g.Vertices[i]) {
			t.Errorf("vertex %d of %s is adjacent to %s", i, h.ID, s)
		}
	}
}

//line gbbasic.gw:2888
func TestUnionAndIntersection(t *testing.T) {
	g, gg := must(Empty(3)), must(Empty(3))
	v, w := g.Vertices, gg.Vertices
	g.NewEdge(&v[0], &v[2], 1)
	g.NewEdge(&v[1], &v[2], 4)
	gg.NewEdge(&w[0], &w[2], 3)
	gg.NewEdge(&w[0], &w[2], 5)
	gg.NewEdge(&w[1], &w[2], 9)
	for _, c := range []struct {
		g    *Graph
		want string
	}{
		{must(Gunion(g, gg, true, false)), "0-2:3 0-2:5 0-2:1 1-2:9 1-2:4 2-1:9 2-1:4 2-0:3 2-0:5 2-0:1"},
		{must(Gunion(g, gg, false, false)), "0-2:1 1-2:4 2-1:4 2-0:1"},
		{must(Intersection(g, gg, true, false)), "0-2:5 1-2:9 2-1:9 2-0:5"},
		{must(Intersection(g, gg, false, false)), "0-2:3 1-2:9 2-1:9 2-0:3"},
	} {
		if s := arcs(c.g); s != c.want {
			t.Errorf("%s has the arcs %s, not %s", c.g.ID, s, c.want)
		}
	}
}

//line gbbasic.gw:2926
func TestLines(t *testing.T) {
	g := must(Complete(4))
	for i := range g.Vertices {
		g.Vertices[i].Z.V = &g.Vertices[0]
	}
	before := arcs(g)
	h := must(Lines(g, false))
	if h.N != 6 || h.M != 24 || strings.Count(tips(&h.Vertices[0]), " ") != 3 {
		t.Errorf("%s has %d vertices and %d arcs", h.ID, h.N, h.M)
	}
	if d := must(Lines(g, true)); d.N != 12 || d.M != 36 {
		t.Errorf("%s has %d vertices and %d arcs", d.ID, d.N, d.M)
	}
	g.NewArc(&g.Vertices[0], &g.Vertices[1], 1)
	if _, err := Lines(g, false); err != gbgraph.InvalidOperand {
		t.Error("a directed graph was accepted:", err)
	}
	if s := arcs(g); !strings.HasSuffix(s, before) {
		t.Errorf("%s was changed to %s", before, s)
	}
	for i := range g.Vertices {
		if g.Vertices[i].Z.V != &g.Vertices[0] {
			t.Errorf("Z.V was changed in vertex %d", i)
		}
	}
}

//line gbbasic.gw:2954
func TestProduct(t *testing.T) {
	g, gg := must(Circuit(5)), must(Complete(4)) // $m=10$, $n=5$, $m'=12$, $n'=4$
	for typ, m := range []int64{10*4 + 12*5, 10 * 12, 10*4 + 12*5 + 10*12} {
		if h := must(Product(g, gg, int64(typ), false)); h.N != 20 || h.M != m {
			t.Errorf("%s has %d vertices and %d arcs", h.ID, h.N, h.M)
		}
	}
	h := must(Product(g, gg, Cartesian, false))
	if s := tips(find(t, h, "1,2")); s != "0,2 1,0 1,1 1,3 2,2" {
		t.Error("1,2 is adjacent to", s)
	}
}

//line gbbasic.gw:2970
func TestInduced(t *testing.T) {
	g := must(Circuit(10))
	for i, k := range []int64{0, -1, -2, -2, 1, -1, 1, 3, 1, -1} {
		g.Vertices[i].Z.I = k
	}
	h := must(Induced(g, "", true, true, false))
	for _, c := range [][2]string{
		{"6", "-1 7:0 7:1 7:2"},
		{"-1", "-2 4 6 8"},
		{"-2", "-1 -2 -2 4"},
		{"7:1", "6 8"},
	} {
		if s := tips(find(t, h, c[0])); h.N != 8 || s != c[1] {
			t.Errorf("%s is adjacent to %s, not %s", c[0], s, c[1])
		}
	}
	h = must(Induced(g, "", false, false, false))
	if s := tips(find(t, h, "-2")); s != "-1 4" {
		t.Errorf("without self-loops, -2 is adjacent to %s", s)
	}

//line gbbasic.gw:2997
	g = must(Empty(4))
	v := g.Vertices
	v[0].Z.I, v[1].Z.I, v[2].Z.I, v[3].Z.I = -1, -2, -1, 1
	g.NewEdge(&v[0], &v[1], 5)
	g.NewEdge(&v[0], &v[3], 9)
	g.NewEdge(&v[1], &v[2], 2)
	if s := arcs(must(Induced(g, "", false, false, false))); s !=
		"-1--2:2 -1-3:9 -2--1:2 3--1:9" {
		t.Error("the induced arcs are", s)
	}

//line gbbasic.gw:2991

//line gbbasic.gw:3009
	g, gg := must(Circuit(5)), must(Complete(4))
	for i := range g.Vertices[:g.N] {
		g.Vertices[i].Z.I, g.Vertices[i].Y.G = IndGraph, gg
	}
	if h := must(Induced(g, "", false, true, false)); h.N != 20 || h.M != 12*5+10*4*4 {
		t.Errorf("%s has %d vertices and %d arcs", h.ID, h.N, h.M)
	}

//line gbbasic.gw:2992
}

//line gbbasic.gw:3021
func TestMixed(t *testing.T) {
	g := must(Board(1, 0, 0, 0, 1, 1, true)) // a directed self-loop
	h := must(Transitive(3))
	h.NewArc(&h.Vertices[2], &h.Vertices[0], 1)
	h.NewArc(&h.Vertices[2], &h.Vertices[0], 1)
	for _, multi := range []bool{false, true} {
		for _, x := range []*Graph{g, h} {
			for _, y := range []*Graph{g, h} {
				must(Gunion(x, y, multi, false))
				must(Intersection(x, y, multi, false))
				must(Product(x, y, Strong, false))
			}
			x.Vertices[0].Z.I = 2
			must(Induced(x, "", true, multi, false))
		}
	}
}
