//line gbrand/gbrand.gw:579
package gbrand

import (
	"maps"
	"math/rand"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbrand/gbrand.gw:593
func must(g *gbgraph.Graph, err error) *gbgraph.Graph {
	if err != nil {
		panic(err)
	}
	return g
}

//line gbrand/gbrand.gw:605
type pair struct{ u, v int64 }

func arcs(g *gbgraph.Graph) (count, minimum map[pair]int64) {
	count, minimum = make(map[pair]int64), make(map[pair]int64)
	for u := range g.AllVertices() {
		for a := range u.AllArcs() {
			p := pair{g.Index(u), g.Index(a.Tip)}
			if count[p] == 0 || a.Len < minimum[p] {
				minimum[p] = a.Len
			}
			count[p]++
		}
	}
	return
}

//line gbrand/gbrand.gw:622
func TestSimple(t *testing.T) {
	g := must(RandomGraph(1000, 5000, 0, false, false, nil, nil, 1, 1, 0))
	if g.N != 1000 || g.M != 10000 || g.ID != "random_graph(1000,5000,0,0,0,0,0,1,1,0)" {
		t.Errorf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
	}
	if g.Vertices[0].Name != "0" || g.Vertices[999].Name != "999" {
		t.Errorf("the vertices are %s through %s", g.Vertices[0].Name, g.Vertices[999].Name)
	}
	count, length := arcs(g)
	for p, c := range count {
		if c != 1 || p.u == p.v || count[pair{p.v, p.u}] != 1 || length[p] != 1 {
			t.Errorf("there are %d arcs of length %d from %d to %d", c, length[p], p.u, p.v)
		}
	}
}

//line gbrand/gbrand.gw:639
func TestLopsided(t *testing.T) {
	d0, d1 := make([]int64, 31), make([]int64, 31)
	for k := range 31 {
		d0[k] = max(int64(0x20000000)>>k, 1)
		d1[30-k] = d0[k]
	}
	g := must(RandomGraph(31, 20000, 1, true, true, d0, d1, 0, 255, 0))
	count, _ := arcs(g)
	if c := count[pair{0, 30}]; c < 4800 || c > 5200 {
		t.Errorf("%d arcs, not about 5000, run from 0 to 30", c)
	}
	if c := count[pair{30, 0}]; c != 0 {
		t.Errorf("a miracle has occurred %d times", c)
	}
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			if a.Len < 0 || a.Len > 255 {
				t.Errorf("the length %d isn't a byte", a.Len)
			}
		}
	}
}

//line gbrand/gbrand.gw:668
func TestMinimum(t *testing.T) {
	for _, directed := range []bool{false, true} {
		g := must(RandomGraph(3, 100, -1, true, directed, nil, nil, 10, 99, 1))
		h := must(RandomGraph(3, 100, 1, true, directed, nil, nil, 10, 99, 1))
		gCount, gLength := arcs(g)
		hCount, hLength := arcs(h)
		if !maps.Equal(gLength, hLength) {
			t.Errorf("the minimum lengths are %v and %v", gLength, hLength)
		}
		for p, c := range gCount {
			want := int64(1)
			if p.u == p.v && !directed {
				want = 2 // a self-loop is represented by two arcs
			}
			if c != want || hCount[p] <= c {
				t.Errorf("%d to %d: there are %d and %d arcs", p.u, p.v, c, hCount[p])
			}
		}
	}
}

//line gbrand/gbrand.gw:692
func TestWalker(t *testing.T) {
	r := rand.New(rand.NewSource(314159))
	for n := int64(1); n <= 100; n++ {

//line gbrand/gbrand.gw:712
		dist := make([]int64, n)
		rest := int64(0x40000000)
		for j := range n - 1 {
			dist[j] = r.Int63n(rest+1) >> r.Intn(8)
			rest -= dist[j]
		}
		dist[n-1] = rest

//line gbrand/gbrand.gw:696
		table := walker(n, dist)
		units := make([]int64, len(table.entry)) // probabilities, times $2^{31}$
		for j, e := range table.entry {
			c := e.prob + 1 - int64(j)<<table.kk
			units[j] += c
			units[e.inx] += 1<<table.kk - c
		}
		for j, c := range units {
			if j < int(n) && c != 2*dist[j] || j >= int(n) && c != 0 {
				t.Errorf("vertex %d of %d has probability %#x/0x80000000", j, n, c)
			}
		}
	}
}

//line gbrand/gbrand.gw:721
func TestBigraph(t *testing.T) {
	g := must(RandomBigraph(50, 30, 200, 1, nil, []int64{1 << 29, 1 << 29}, 1, 5, 9))
	if g.N != 80 || g.N1() != 50 || g.M != 400 || g.ID != "random_bigraph(50,30,200,1,0,dist,1,5,9)" {
		t.Errorf("%s has %d+%d vertices and %d arcs", g.ID, g.N1(), g.N-g.N1(), g.M)
	}
	count, _ := arcs(g)
	for p := range count {
		if (p.u < 50) == (p.v < 50) || max(p.u, p.v) > 51 {
			t.Errorf("there's an arc from %d to %d", p.u, p.v)
		}
	}
}

//line gbrand/gbrand.gw:735
func TestLengths(t *testing.T) {
	g := must(RandomGraph(20, 100, 1, true, false, nil, nil, 1, 1, 2))
	if err := RandomLengths(g, false, 100, 102, []int64{1 << 29, 0, 1 << 29}, 5); err != nil {
		t.Fatal(err)
	}
	if g.ID != "random_lengths(random_graph(20,100,1,1,0,0,0,1,1,2),0,100,102,dist,5)" {
		t.Error("the new ID is", g.ID)
	}
	total := make(map[int64]int)
	for u := range g.AllVertices() {
		for a := range u.AllArcs() {
			if a.Len != a.Partner.Len {
				t.Errorf("an edge has lengths %d and %d", a.Len, a.Partner.Len)
			}
			total[a.Len]++
		}
	}
	if total[100] < 60 || total[102] < 60 || total[100]+total[102] != 200 {
		t.Errorf("the lengths have the distribution %v", total)
	}
}

//line gbrand/gbrand.gw:760
func TestPanic(t *testing.T) {
	bad := []int64{1 << 30, 1}
	g := must(RandomGraph(2, 2, 1, false, false, nil, nil, 1, 1, 0))
	random := func(n int64, from, to []int64, minLen, maxLen int64) error {
		_, err := RandomGraph(n, 1, 1, false, false, from, to, minLen, maxLen, 0)
		return err
	}
	_, bigraph := RandomBigraph(1, 2, 1, 1, nil, bad, 1, 1, 0)
	for i, c := range []struct {
		err  error
		code gbgraph.PanicCode
	}{
		{random(0, nil, nil, 1, 1), gbgraph.BadSpecs},
		{random(2, nil, nil, 2, 1), gbgraph.VeryBadSpecs},
		{random(2, nil, nil, -1<<63, 1<<63-1), gbgraph.BadSpecs + 1},
		{random(2, []int64{-1, 1}, nil, 1, 1), gbgraph.InvalidOperand},
		{random(2, nil, bad, 1, 1), gbgraph.InvalidOperand + 6},
		{random(2, nil, bad[1:], 1, 1), gbgraph.InvalidOperand + 7},
		{bigraph, gbgraph.InvalidOperand + 6},
		{RandomLengths(nil, true, 1, 1, nil, 0), gbgraph.MissingOperand},
		{RandomLengths(g, false, 2, 1, nil, 0), gbgraph.VeryBadSpecs},
		{RandomLengths(g, false, 1, 2, bad, 0), gbgraph.InvalidOperand + 1},
	} {
		if c.err != c.code {
			t.Errorf("case %d led to %v, not %v", i, c.err, c.code)
		}
	}
	if g.Vertices[0].Arcs.Len != 1 || g.ID != "random_graph(2,2,1,0,0,0,0,1,1,0)" {
		t.Error("unsuccessful randomization has changed the graph", g.ID)
	}
}
