//line gbwords.gw:576
package gbwords

import (
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

const dataDir = "../data"

func TestWordCounts(t *testing.T) {
	cases := []struct {
		name      string
		wt        []int64
		threshold int64
		want      int64
	}{
		{"common", []int64{1, 0, 0, 0, 0, 0, 0, 0, 0}, 1, 3300},
		{"common or advanced", []int64{1, 1, 0, 0, 0, 0, 0, 0, 0}, 1, 4494},
		{"all", nil, 0, 5757},
	}
	for _, c := range cases {
		g, err := Words(0, c.wt, c.threshold, 0, dataDir)
		if err != nil {
			t.Fatalf("%s: Words failed: %v", c.name, err)
		}
		if g.N != c.want {
			t.Errorf("%s: %d vertices, not %d", c.name, g.N, c.want)
		}
	}
}

//line gbwords.gw:612
func TestDocumentedExamples(t *testing.T) {
	cases := []struct {
		name string
		w    []int64
		th   int64
		want int64
	}{
		{"common", []int64{1}, 1, 3300},
		{"non-unusual", []int64{1, 1}, 1, 4494},
		{"all", make([]int64, 9), 0, 5757},
	}
	for _, c := range cases {
		g, err := Words(0, c.w, c.th, 0, dataDir)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if g.N != c.want {
			t.Errorf("%s: %d vertices, not %d", c.name, g.N, c.want)
		}
	}
}

//line gbwords.gw:638
func TestLeastCommon(t *testing.T) {
	neg := []int64{-1, -1, -1, -1, -1, -1, -1, -1, -1}
	rare, err := Words(10, neg, -0x7fffffff, 0, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if rare.N != 10 {
		t.Fatalf("%d vertices, not 10", rare.N)
	}
	common, err := Words(2000, nil, 0, 0, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	for i := int64(0); i < rare.N; i++ {
		if FindWord(common, rare.Vertices[i].Name, nil) != nil {
			t.Errorf("%q is among the 2000 most common words", rare.Vertices[i].Name)
		}
	}
}

//line gbwords.gw:663
func TestWordStructure(t *testing.T) {
	g, err := Words(2000, nil, 0, 0, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if g.ID != "words(2000,0,0,0)" {
		t.Errorf("ID = %q", g.ID)
	}
	if g.UtilTypes != "IZZZZZIZZZZZZZ" {
		t.Errorf("UtilTypes = %q", g.UtilTypes)
	}
	if g.N != 2000 {
		t.Fatalf("%d vertices, not 2000", g.N)
	}
	for i := int64(1); i < g.N; i++ {
		if g.Vertices[i-1].U.I < g.Vertices[i].U.I {
			t.Fatalf("The weight increases: vertex %d(%d) < vertex %d(%d)",
				i-1, g.Vertices[i-1].U.I, i, g.Vertices[i].U.I)
		}
	}

//line gbwords.gw:687
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			if a.Len != 1 {
				t.Fatalf("The length of an arc is %d, not 1", a.Len)
			}
			k := a.A.I
			if k < 0 || k > 4 {
				t.Fatalf("Position %d is out of range", k)
			}
			diff := 0
			for p := 0; p < 5; p++ {
				if v.Name[p] != a.Tip.Name[p] {
					diff++
				}
			}
			if diff != 1 || v.Name[k] == a.Tip.Name[k] {
				t.Fatalf("%q and %q don't differ only in position %d",
					v.Name, a.Tip.Name, k)
			}
		}
	}

//line gbwords.gw:684
}

//line gbwords.gw:712
func TestWordDeterminism(t *testing.T) {
	g1, err := Words(500, nil, 0, 7, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	g2, err := Words(500, nil, 0, 7, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	for i := int64(0); i < g1.N; i++ {
		if g1.Vertices[i].Name != g2.Vertices[i].Name {
			t.Fatalf("Vertex %d: %q != %q", i, g1.Vertices[i].Name, g2.Vertices[i].Name)
		}
	}
}

//line gbwords.gw:734
func TestFindWord(t *testing.T) {
	g, err := Words(2000, nil, 0, 0, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	top := g.Vertices[0].Name
	if v := FindWord(g, top, nil); v != &g.Vertices[0] {
		t.Fatalf("FindWord(%q) = %v, not the first vertex", top, v)
	}
	if v := FindWord(g, "22222", nil); v != nil {
		t.Errorf("FindWord(\"22222\") = %v, not nil", v)
	}
	q := "2" + top[1:]
	var neighbors []*Vertex
	FindWord(g, q, func(v *Vertex) { neighbors = append(neighbors, v) })
	if len(neighbors) == 0 {
		t.Errorf("%q should have neighbors, at least %q", q, top)
	}
	for _, v := range neighbors {
		if !matchExcept(q, v.Name, 0) {
			t.Errorf("%q isn't a neighbor of %q", v.Name, q)
		}
	}
}

//line gbwords.gw:764
func TestWordBadSpecs(t *testing.T) {
	if _, err := Words(10, []int64{0, 0, 100000, 0, 0, 0, 0, 0, 0}, 0, 0, dataDir); err != gbgraph.BadSpecs {
		t.Errorf("The error is %v, not BadSpecs", err)
	}
	if _, err := Words(10, []int64{0, 0, 200000, 0, 0, 0, 0, 0, 0}, 0, 0, dataDir); err != gbgraph.VeryBadSpecs {
		t.Errorf("The error is %v, not VeryBadSpecs", err)
	}
}
