//line gblisa.gw:644
package gblisa

import (
	"slices"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gblisa.gw:657
func must[T any](result T, err error) T {
	if err != nil {
		panic(err)
	}
	return result
}

const dir = "../data"

//line gblisa.gw:667
func TestGiantMatrix(t *testing.T) {
	full := must(Lisa(0, 0, 0, 0, 0, 0, 0, 0, 0, dir)).Pix
	for _, s := range [][9]int64{
		{3, 3, 1000, 100, 103, 100, 103, 0, 0},
		{3, 3, 1000, 100, 104, 100, 102, 100, 1200},
		{7, 11, 255, 0, 5, 246, 250, 1, 0},
		{5, 3, 99, 340, 360, 0, 17, 10000, 20000},
		{1, 1, 22950000, 0, 0, 0, 0, 0, 0},
	} {
		a := must(Lisa(s[0], s[1], s[2], s[3], s[4], s[5], s[6], s[7], s[8], dir))
		m, n, d, m0, n0, capM, capN := a.M, a.N, a.D, a.M0, a.N0, a.M1-a.M0, a.N1-a.N0
		sum := make([]int64, m*n)
		for kappa := range m * capM {
			for lambda := range n * capN {
				sum[kappa/capM*n+lambda/capN] += full[(m0+kappa/m)*maxN+n0+lambda/n]
			}
		}

//line gblisa.gw:689
		d0, d1 := s[7], s[8]
		if d1 == 0 {
			d1 = 255 * capM * capN
		}
		for i, x := range sum {
			sum[i] = max(0, min(d, d*(x-d0)/(d1-d0)))
		}
		if !slices.Equal(sum, a.Pix) {
			t.Errorf("%s is %v, not %v", a.ID, a.Pix, sum)
		}

//line gblisa.gw:685
	}
}

//line gblisa.gw:703
func TestExamples(t *testing.T) {
	full := must(Lisa(0, 0, 0, 0, 0, 0, 0, 0, 0, dir))
	if full.ID != "lisa(360,250,255,0,360,0,250,0,22950000)" {
		t.Errorf("the default matrix is %s", full.ID)
	}
	if slices.Min(full.Pix) < 0 || slices.Max(full.Pix) > 255 {
		t.Error("the original data isn't between 0 and 255")
	}
	tenths := must(Lisa(36, 25, 25500, 0, 0, 0, 0, 0, 0, dir))
	million := must(Lisa(1000, 1000, 255, 0, 250, 0, 250, 0, 0, dir))
	binary := must(Lisa(0, 0, 1, 0, 0, 0, 0, 0, 100*360*250, dir))
	sum := make([]int64, 36*25)
	for i, x := range full.Pix {
		k, l := i/250, i%250
		sum[k/10*25+l/10] += x
		if (x >= 100) != (binary.Pix[i] == 1) {
			t.Errorf("pixel [%d,%d] is %d, but its bit is %d", k, l, x, binary.Pix[i])
		}

//line gblisa.gw:729
		for j := range 16 {
			if k < 250 && million.Pix[(4*k+j/4)*1000+4*l+j%4] != x {
				t.Errorf("pixel [%d,%d] isn't replicated", k, l)
			}
		}

//line gblisa.gw:722
	}
	if !slices.Equal(sum, tenths.Pix) {
		t.Error("the sums of 10 by 10 subsquares are wrong")
	}
}

//line gblisa.gw:736
func TestRegions(t *testing.T) {
	for _, r := range []struct {
		Region
		m, n int64
	}{{Smile, 16, 32}, {Eyes, 19, 49}} {
		a := must(Lisa(0, 0, 0, r.M0, r.M1, r.N0, r.N1, 0, 0, dir))
		if a.M != r.m || a.N != r.n {
			t.Errorf("%s isn't %d by %d", a.ID, r.m, r.n)
		}
	}
}

func TestBadSpecs(t *testing.T) {
	for _, s := range [][7]int64{
		{100, 100, 0, 0, 0, 0, 1}, {360, 400, 0, 0, 0, 0, 1}, {-1, 0, 0, 0, 0, 0, 1},
		{0, 0, 250, 0, 0, 0, 2}, {0, 0, 9, 8, 0, 0, 2},
		{0, 0, 0, 0, 22950000, 0, 3}, {0, 0, 0, 0, 5, 5, 3},
		{0, 0, 0, 0, 0, 1 << 31, 4},
	} {
		_, err := Lisa(0, 0, 0, s[0], s[1], s[2], s[3], s[4], s[5], dir)
		if err != gbgraph.BadSpecs+gbgraph.PanicCode(s[6]) {
			t.Errorf("%v gives %v", s, err)
		}
	}
}

//line gblisa.gw:768
func TestRegionGraph(t *testing.T) {
	for d := int64(1); d <= 20; d++ {
		a := must(Lisa(40, 50, d, 0, 0, 0, 0, 0, 0, dir)).Pix
		g := must(PlaneLisa(40, 50, d, 0, 0, 0, 0, 0, 0, dir))

//line gblisa.gw:795
		least := make([]int64, 2000)
		for i := range least {
			least[i] = int64(i)
		}
		for changed := true; changed; {
			changed = false
			neighbors(func(i, j int) {
				if a[i] == a[j] && least[i] != least[j] {
					least[i] = min(least[i], least[j])
					least[j] = least[i]
					changed = true
				}
			})
		}

//line gblisa.gw:773
		edges := make(map[[2]int64]bool)
		neighbors(func(i, j int) {
			if p, q := least[i], least[j]; p != q {
				edges[[2]int64{p, q}], edges[[2]int64{q, p}] = true, true
			}
		})

//line gblisa.gw:811
		last := make(map[int64]int64)
		for i, p := range least {
			last[p] = int64(i)
		}
		if g.N != int64(len(last)) || g.M != int64(len(edges)) {
			t.Errorf("%s has %d vertices and %d arcs, not %d and %d",
				g.ID, g.N, g.M, len(last), len(edges))
		}
		for v := range g.AllVertices() {
			p := v.Y.I
			if least[p] != p || last[p] != v.Z.I || a[p] != v.X.I {
				t.Errorf("region %s of %s is [%d,%d], with value %d", v.Name, g.ID, p, v.Z.I, v.X.I)
			}
			for e := range v.AllArcs() {
				if !edges[[2]int64{p, e.Tip.Y.I}] {
					t.Errorf("%s: regions %s and %s don't touch", g.ID, v.Name, e.Tip.Name)
				}
			}
		}

//line gblisa.gw:780
	}
}

func neighbors(visit func(i, j int)) { // all neighboring pixels of a $40\times50$ matrix
	for i := range 2000 {
		if i%50 > 0 {
			visit(i-1, i)
		}
		if i >= 50 {
			visit(i-50, i)
		}
	}
}

//line gblisa.gw:836
func TestVertex1294(t *testing.T) {
	g := must(PlaneLisa(100, 100, 50, 1, 300, 1, 200, 50*299*199, 200*299*199, dir))
	if g.ID != "plane_lisa(100,100,50,1,300,1,200,2975050,11900200)" ||
		g.N != 2452 || g.M != 10814 || g.UU.I != 100 || g.VV.I != 100 {
		t.Errorf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
	}
	facts := func(v *gbgraph.Vertex) [3]int64 { return [3]int64{v.X.I, v.Y.I, v.Z.I} }
	v := &g.Vertices[1294]
	if v.Name != "1294" || facts(v) != [3]int64{11, 2407, 2408} {
		t.Errorf("vertex 1294 is %s: %v", v.Name, facts(v))
	}
	var tips [][3]int64
	for a := range v.AllArcs() {
		tips = append(tips, facts(a.Tip))
	}
	if !slices.Equal(tips, [][3]int64{{12, 2409, 2409}, {8, 2308, 2308},
		{10, 2406, 2508}, {10, 2307, 2307}}) {
		t.Errorf("vertex 1294 is adjacent to %v", tips)
	}
}

//line gblisa.gw:858
func TestBiLisa(t *testing.T) {
	a := must(Lisa(0, 0, 65535, Smile.M0, Smile.M1, Smile.N0, Smile.N1, 0, 0, dir)).Pix
	for _, dark := range []bool{false, true} {
		g := must(BiLisa(0, 0, Smile.M0, Smile.M1, Smile.N0, Smile.N1, 30000, dark, dir))
		if g.N != 48 || g.N1() != 16 {
			t.Errorf("%s has %d+%d vertices", g.ID, g.N1(), g.N-g.N1())
		}
		count := int64(0)
		for _, x := range a {
			if (x < 30000) == dark {
				count++
			}
		}
		if g.M != 2*count {
			t.Errorf("%s has %d arcs, not %d", g.ID, g.M, 2*count)
		}

//line gblisa.gw:879
		for v := range g.AllVertices() {
			for e := range v.AllArcs() {
				k, l := min(g.Index(v), g.Index(e.Tip)), max(g.Index(v), g.Index(e.Tip))-16
				if x := a[k*32+l]; e.B.I != x || (x < 30000) != dark {
					t.Errorf("%s: %s--%s has value %d, not %d", g.ID, v.Name, e.Tip.Name, e.B.I, x)
				}
			}
		}

//line gblisa.gw:875
	}
}
