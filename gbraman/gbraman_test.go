//line gbraman.gw:791
package gbraman

import (
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbraman.gw:803
func must(g *gbgraph.Graph, err error) *gbgraph.Graph {
	if err != nil {
		panic(err)
	}
	return g
}

//line gbraman.gw:889
func once(v *gbgraph.Vertex) func(func(*gbgraph.Arc) bool) {
	return func(yield func(*gbgraph.Arc) bool) {
		for a := range v.AllArcs() {
			if a.Next != nil && a.Next.A.I == a.A.I {
				continue
			}
			if !yield(a) {
				return
			}
		}
	}
}

//line gbraman.gw:815
func TestEigenvalues(t *testing.T) {
	cases := 0
	for _, p := range []int64{2, 3, 5, 7, 11, 13, 17} {
		for q := int64(3); q < 30; q += 2 {
			for typ := int64(1); typ <= 4; typ++ {
				g, err := Raman(p, q, typ, 0)
				if err != nil || g.N > 400 {
					continue
				}
				cases++

//line gbraman.gw:838
				parity := map[*gbgraph.Vertex]int{&g.Vertices[0]: 0}
				bipartite := true
				for list := []*gbgraph.Vertex{&g.Vertices[0]}; len(list) > 0; list = list[1:] {
					for a := range list[0].AllArcs() {
						if d, seen := parity[a.Tip]; !seen {
							parity[a.Tip] = 1 - parity[list[0]]
							list = append(list, a.Tip)
						} else if d == parity[list[0]] {
							bipartite = false
						}
					}
				}
				if int64(len(parity)) != g.N || bipartite != (typ == 4) {
					t.Errorf("%s: %d vertices reached, bipartite=%v", g.ID, len(parity), bipartite)
				}

//line gbraman.gw:826

//line gbraman.gw:858
				k := float64(p + 1)
				m := make([][]float64, g.N)
				for i := range m {
					v := &g.Vertices[i]
					m[i] = make([]float64, g.N)
					for j := range m {
						m[i][j] = k * k / float64(g.N)
						if bipartite {
							m[i][j] *= 2 * float64(1-(parity[v]+parity[&g.Vertices[j]])%2)
						}
					}
					m[i][i] += 4*float64(p) + 1e-6
					for a := range once(v) {
						for b := range once(a.Tip) {
							m[i][g.Index(b.Tip)]--
						}
					}
				}
				for i := range m {
					if m[i][i] <= 0 {
						t.Fatalf("%s isn't a Ramanujan graph", g.ID)
					}
					for j := i + 1; j < len(m); j++ {
						f := m[j][i] / m[i][i]
						for l := i; l < len(m); l++ {
							m[j][l] -= f * m[i][l]
						}
					}
				}

//line gbraman.gw:827
			}
		}
	}
	if cases != 110 {
		t.Errorf("there were %d cases", cases)
	}
}

//line gbraman.gw:906
func TestArcNumbers(t *testing.T) {
	for _, s := range [][3]int64{{2, 3, 1}, {2, 17, 2}, {3, 5, 4}, {11, 5, 2}, {19, 5, 3}, {71, 3, 4}} {
		p, q, typ := s[0], s[1], s[2]
		g, gg := must(Raman(p, q, typ, 0)), must(Raman(p, q, typ, 1))
		for i := range g.N {
			v, next := &g.Vertices[i], int64(0)
			neighbors := make(map[int64]bool)
			for a := range once(v) {
				if a.A.I != next {
					t.Fatalf("%s: arc %d of %s is numbered %d", g.ID, next, v.Name, a.A.I)
				}
				next++
				neighbors[g.Index(a.Tip)] = true
			}
			delete(neighbors, i)

//line gbraman.gw:927
			last := int64(-1)
			for a := range gg.Vertices[i].AllArcs() {
				if !neighbors[gg.Index(a.Tip)] || a.A.I <= last {
					t.Errorf("%s: %s has a bad arc numbered %d", gg.ID, v.Name, a.A.I)
				}
				delete(neighbors, gg.Index(a.Tip))
				last = a.A.I
			}
			if next != p+1 || len(neighbors) != 0 {
				t.Errorf("%s: %s has %d arcs and lacks %d", g.ID, v.Name, next, len(neighbors))
			}

//line gbraman.gw:922
		}
	}
}

//line gbraman.gw:943
func TestExamples(t *testing.T) {
	for _, s := range []struct {
		p, q, typ, reduce, n, m int64
		id                      string
	}{
		{2, 3, 1, 0, 4, 14, "raman(2,3,1,0)"},
		{2, 43, 0, 0, 79464, 3 * 79464, "raman(2,43,4,0)"},
		{3, 46337, 1, 0, 46338, 4 * 46338, "raman(3,46337,1,0)"},
		{31, 3, 0, 4, 12, 96, "raman(31,3,3,4)"},
	} {
		g := must(Raman(s.p, s.q, s.typ, s.reduce))
		if g.N != s.n || g.M != s.m || g.ID != s.id {
			t.Errorf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
		}
	}
}

//line gbraman.gw:963
func TestBadSpecs(t *testing.T) {
	for _, s := range []struct {
		p, q, typ int64
		err       gbgraph.PanicCode
	}{
		{3, 2, 1, gbgraph.VeryBadSpecs},
		{3, 46349, 1, gbgraph.VeryBadSpecs},
		{1, 5, 1, gbgraph.VeryBadSpecs + 1},
		{5, 33, 1, gbgraph.BadSpecs + 1},
		{2, 5, 1, gbgraph.BadSpecs + 2},
		{5, 5, 1, gbgraph.BadSpecs + 3},
		{3, 5, 3, gbgraph.BadSpecs + 4},
		{3, 1291, 0, gbgraph.BadSpecs + 5},
		{1 << 28, 3, 1, gbgraph.BadSpecs + 6},
		{9, 5, 1, gbgraph.BadSpecs + 7},
	} {
		if g, err := Raman(s.p, s.q, s.typ, 0); g != nil || err != s.err {
			t.Errorf("Raman(%d,%d,%d,0) gives error %v, not %v", s.p, s.q, s.typ, err, s.err)
		}
	}
}
