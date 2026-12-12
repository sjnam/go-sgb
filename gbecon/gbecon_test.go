//line gbecon.gw:710
package gbecon

import (
	"slices"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbecon.gw:723
func must(n, omit, threshold, seed int64) *gbgraph.Graph {
	g, err := Econ(n, omit, threshold, seed, "../data")
	if err != nil {
		panic(err)
	}
	return g
}

func names(g *gbgraph.Graph) (list []string) {
	for v := range g.AllVertices() {
		list = append(list, v.Name)
	}
	return
}

func flow(g *gbgraph.Graph, from, to string) int64 {
	list := names(g)
	u, v := &g.Vertices[slices.Index(list, from)], &g.Vertices[slices.Index(list, to)]
	for a := range u.AllArcs() {
		if a.Tip == v {
			return a.A.I
		}
	}
	return 0
}

//line gbecon.gw:750
func TestApparel(t *testing.T) {
	g := must(0, 0, 0, 0)
	for _, c := range []struct {
		from, to string
		flow     int64
	}{
		{"Apparel", "Apparel", 9259},
		{"Apparel", "Household furniture", 44},
		{"Apparel", "Users", 42172},
		{"Users", "Apparel", 19409},
		{"Petroleum and natural gas production", "Users", -27032},
	} {
		if f := flow(g, c.from, c.to); f != c.flow {
			t.Errorf("the flow from %s to %s is %d, not %d", c.from, c.to, f, c.flow)
		}
	}
	for i, total := range map[int]int64{
		slices.Index(names(g), "Apparel"): 54031, 79: 457090, 80: 3999362} {
		if v := g.Vertices[i]; v.Y.I != total {
			t.Errorf("the total for %s is %d, not %d", v.Name, v.Y.I, total)
		}
	}
	if list := names(g)[79:]; !slices.Equal(list, []string{"Adjustments", "Users"}) {
		t.Errorf("the special vertices are called %q", list)
	}
}

//line gbecon.gw:781
func TestCirculation(t *testing.T) {
	for n := int64(3); n <= 81; n++ {
		g := must(n, 0, 0, n%3)
		in, out := make([]int64, g.N), make([]int64, g.N)
		for v := range g.AllVertices() {
			for a := range v.AllArcs() {
				in[g.Index(a.Tip)] += a.A.I
				out[g.Index(v)] += a.A.I
				if a.A.I < 0 && a.Tip.Name != "Users" || a.A.I == 0 || a.Len != 1 {
					t.Errorf("%s: flow from %s to %s is %d", g.ID, v.Name, a.Tip.Name, a.A.I)
				}
			}
		}
		sum := int64(0)
		for i, v := range g.Vertices[:g.N] {
			sum += out[i]
			if in[i] != v.Y.I || out[i] != v.Y.I {
				t.Errorf("%s: %s has %d in, %d out, total %d",
					g.ID, v.Name, in[i], out[i], v.Y.I)
			}
		}
		if n == 81 && sum != 7198847+3999362 {
			t.Errorf("the sum of all flows is %d", sum)
		}
	}
}

//line gbecon.gw:809
func TestParameters(t *testing.T) {
	for _, c := range []struct{ n, omit, threshold, n1, m int64 }{
		{0, 2, 0, 79, 4602}, {79, 2, 1, 79, 4473}, {0, 2, 6000, 79, 72},
		{0, 0, 0, 81, 4902}, {81, 0, 0, 81, 4902}, {0, 1, 0, 80, 4742},
	} {
		if g := must(c.n, c.omit, c.threshold, 0); g.N != c.n1 || g.M != c.m {
			t.Errorf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
		}
	}
}

//line gbecon.gw:823
func TestGrowth(t *testing.T) {
	if list := names(must(2, 2, 0, 0)); !slices.Equal(list, []string{"Goods", "Services"}) {
		t.Errorf("two sectors are %q", list)
	}
	a := []string{"Goods", "Indirect services", "Direct services"}
	b := []string{"Natural resources", "Services", "Manufacturing"}
	count := 0
	for seed := range int64(100) {
		list := names(must(3, 2, 0, seed))
		if slices.Equal(list, a) {
			count++
		} else if seed == 0 || !slices.Equal(list, b) {
			t.Errorf("three sectors are %q when the seed is %d", list, seed)
		}
	}
	if count < 30 || count > 70 {
		t.Errorf("services were subdivided %d times in 100", count)
	}
}

//line gbecon.gw:844
func TestSICCodes(t *testing.T) {
	for v := range must(80, 1, 0, 0).AllVertices() {
		a := v.Z.A
		if a == nil || a.Next != nil || a.Len < 1 || a.Len > 80 {
			t.Errorf("%s has a bad list of SIC codes", v.Name)
		}
	}
	for n := int64(3); n < 81; n++ {
		g := must(n, 0, 0, n%4)
		var codes []int64
		for v := range g.AllVertices() {
			if (v.Z.A == nil) != (v.Name == "Users") {
				t.Errorf("%s: %s has a bad list of SIC codes", g.ID, v.Name)
			}
			for a := v.Z.A; a != nil; a = a.Next {
				codes = append(codes, a.Len)
			}
		}
		slices.Sort(codes)
		if len(codes) != 80 || len(slices.Compact(codes)) != 80 || codes[79] != 80 {
			t.Errorf("%s: the codes are %d", g.ID, codes)
		}
	}
}

//line gbecon.gw:874
func TestPrinting(t *testing.T) {
	g := must(40, 0, 400, -111)
	v := &g.Vertices[11]
	if g.ID != "econ(40,0,400,-111)" || g.M != 512 ||
		v.Name != "Printing and publishing" || v.Y.I != 69451 {
		t.Errorf("%s has %d arcs, and vertex 11 is %s", g.ID, g.M, v.Name)
	}
	type fact struct {
		name        string
		total, flow int64
	}
	var facts []fact
	for a := range v.AllArcs() {
		facts = append(facts, fact{a.Tip.Name, a.Tip.Y.I, a.A.I})
	}
	if !slices.Equal(facts, []fact{
		{"Food, liquor, and candy", 300724, 1863},
		{"Cigarettes, cigars, tobacco", 24445, 195},
		{"Printing and publishing", 69451, 6089},
		{"Business support services", 463594, 8369},
		{"Personal services", 827615, 9073},
		{"Users", 3999362, 30676}}) {
		t.Errorf("the arcs from vertex 11 are %v", facts)
	}
}
