//line gbplane.gw:859
package gbplane

import (
	"slices"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbmiles"
)

//line gbplane.gw:873
func must(g *gbgraph.Graph, err error) *gbgraph.Graph {
	if err != nil {
		panic(err)
	}
	return g
}

//line gbplane.gw:951
func area(g *gbgraph.Graph, i, j, k int) int64 {
	u, v, w := &g.Vertices[i], &g.Vertices[j], &g.Vertices[k]
	return (v.X.I-u.X.I)*(w.Y.I-u.Y.I) - (v.Y.I-u.Y.I)*(w.X.I-u.X.I)
}

func inside(g *gbgraph.Graph, i, j, k, l int) bool { // is $l$ inside the circle $ijk$?
	power := func(i int) int64 {
		dx, dy := g.Vertices[i].X.I-g.Vertices[l].X.I, g.Vertices[i].Y.I-g.Vertices[l].Y.I
		return dx*dx + dy*dy
	}
	return power(i)*area(g, l, j, k)+power(j)*area(g, l, k, i)+power(k)*area(g, l, i, j) > 0
}

//line gbplane.gw:881
func TestIntSqrt(t *testing.T) {
	if intSqrt(0) != 0 || intSqrt(1) != 1024 || intSqrt(2) != 1448 {
		t.Errorf("the first values are %d, %d, %d", intSqrt(0), intSqrt(1), intSqrt(2))
	}
	for x := int64(1); x < 1<<31; x += 1 + x/999 {
		if s := intSqrt(x); x<<20-s > s*s || s*s >= x<<20+s {
			t.Errorf("intSqrt(%d)=%d", x, s)
		}
	}
}

//line gbplane.gw:898
func TestBruteForce(t *testing.T) {
	const n = 12
	for seed := range int64(100) {
		g := must(Plane(n, 0, 0, true, 0, seed))
		var edge [n + 1][n + 1]bool
		for i := range n {
			for j := range n {
				if i != j /*line gbplane.gw:931*/ {
//line gbplane.gw:932
					left := 0 // the number of points to the left of $ij$
					for k := range n {
						if k != i && k != j && area(g, i, j, k) > 0 {
							left++
							empty := true
							for l := range n {
								empty = empty && (l == i || l == j || l == k || !inside(g, i, j, k, l))
							}
							if empty {
								edge[i][j], edge[j][i] = true, true
							}
						}
					}
					if left == 0 || left == n-2 {
						edge[i][n], edge[n][i], edge[i][j] = true, true, true
					}
				} /*line gbplane.gw:905*/
//line gbplane.gw:906
			}
		}
		for i := range n + 1 {
			v := &g.Vertices[i]
			for j := range n + 1 {
				if edge[i][j] != adjacent(v, &g.Vertices[j]) {
					t.Errorf("%s: is %d adjacent to %d?", g.ID, i, j)
				}
			}
		}
	}
}

func adjacent(u, v *gbgraph.Vertex) bool {
	for a := range u.AllArcs() {
		if a.Tip == v {
			return true
		}
	}
	return false
}

//line gbplane.gw:969
func TestDegeneracy(t *testing.T) {
	for n := int64(2); n <= 60; n++ {
		for size := int64(1); size <= 8; size++ {
			g := must(Plane(n, size, size, true, 0, n*size))
			if g.N != n+1 || g.M != 6*(n-1) {
				t.Errorf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
			}
			for v := range g.AllVertices() {
				var tips []int64
				for a := range v.AllArcs() {
					tips = append(tips, g.Index(a.Tip))
				}
				slices.Sort(tips)
				if len(slices.Compact(tips)) < min(int(n), 3) || slices.Contains(tips, g.Index(v)) {
					t.Errorf("%s: vertex %s is adjacent to %d", g.ID, v.Name, tips)
				}
			}
		}
	}
}

//line gbplane.gw:991
func TestRejection(t *testing.T) {
	full, half := must(Plane(1000, 0, 0, true, 0, 5)), must(Plane(1000, 0, 0, true, 32768, 5))
	if half.M < full.M*4/10 || half.M > full.M*6/10 {
		t.Errorf("%d of %d arcs were not rejected", half.M, full.M)
	}
	if g := must(Plane(1000, 0, 0, true, 65536, 5)); g.M != 0 {
		t.Errorf("%s has %d arcs", g.ID, g.M)
	}
	for _, c := range []struct {
		n, x, y int64
		err     gbgraph.PanicCode
	}{{1, 5, 5, gbgraph.VeryBadSpecs}, {2, 16385, 1, gbgraph.BadSpecs}, {2, 1, 16385, gbgraph.BadSpecs}} {
		if _, err := Plane(c.n, c.x, c.y, false, 0, 0); err != c.err {
			t.Errorf("Plane(%d,%d,%d) gives %v", c.n, c.x, c.y, err)
		}
	}
}

//line gbplane.gw:1013
func TestMileage(t *testing.T) {
	for _, n := range []int64{1, 2, 3, 50, 128, 0, 200} {
		g := must(PlaneMiles(n, 1, -2, 3, true, 0, n, "../data"))
		h := must(gbmiles.Miles(n, 1, -2, 3, 0, 0, n, "../data"))
		if g.N != h.N+1 || g.M != 6*(h.N-1) || g.Vertices[h.N].Name != "INF" {
			t.Errorf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
		}
		for i := range h.N {
			u, v := &g.Vertices[i], &h.Vertices[i]
			if u.Name != v.Name {
				t.Errorf("%s: vertex %d is %s, not %s", g.ID, i, u.Name, v.Name)
			}
			length := map[int64]int64{h.N: Infty}
			for a := range v.AllArcs() {
				length[h.Index(a.Tip)] = a.Len
			}
			for a := range u.AllArcs() {
				if l := length[g.Index(a.Tip)]; a.Len != l {
					t.Errorf("%s--%s has length %d, not %d", u.Name, a.Tip.Name, a.Len, l)
				}
			}
		}
	}
}

//line gbplane.gw:1043
func TestSaintLouis(t *testing.T) {
	g := must(PlaneMiles(50, 500, -100, 1, true, 40000, 271818, "../data"))
	v := &g.Vertices[14]
	if g.ID != "plane_miles(50,500,-100,1,1,40000,271818)" || g.N != 51 || g.M != 96 ||
		v.Name != "Saint Louis, MO" || v.W.I != 453085 ||
		v.X.I != 3293 || v.Y.I != 1785 || v.Z.I != 24 {
		t.Errorf("%s has %d arcs, and vertex 14 is %s", g.ID, g.M, v.Name)
	}
	var tips []string
	var lengths []int64
	for a := range v.AllArcs() {
		tips, lengths = append(tips, a.Tip.Name), append(lengths, a.Len)
	}
	if !slices.Equal(tips, []string{"Waterloo, IA", "South Bend, IN", "San Diego, CA"}) ||
		!slices.Equal(lengths, []int64{373, 358, 1875}) {
		t.Errorf("the neighbors of Saint Louis are %q, at distances %d", tips, lengths)
	}
}
