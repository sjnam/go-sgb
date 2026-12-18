//line gbbooks.gw:574
package gbbooks

import (
	"fmt"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbbooks.gw:587
const dir = "../data"

func must(g *gbgraph.Graph, err error) *gbgraph.Graph {
	if err != nil {
		panic(err)
	}
	return g
}

//line gbbooks.gw:601
func TestBooks(t *testing.T) {
	for _, c := range []struct {
		title                string
		characters, chapters int64
		first, last          string
	}{
		{"anna", 138, 239, "1.1", "8.19"},
		{"david", 87, 64, "1", "64"},
		{"jean", 80, 356, "1.1.1", "5.9.6"},
		{"huck", 74, 43, "1", "43"},
		{"homer", 561, 24, "1", "24"},
	} {
		g := must(Book(c.title, 0, 0, 0, 0, 1, 1, 0, dir))
		if s := fmt.Sprintf("book(%q,%d,0,1,%d,1,1,0)", c.title, c.characters, c.chapters); g.ID != s {
			t.Errorf("the graph is %s, not %s", g.ID, s)
		}

//line gbbooks.gw:623
		weight := c.chapters
		for v := range g.AllVertices() {
			if v.Y.I < 1 || v.Y.I > weight || v.X.I != 0 || v.U.I <= 0 || v.U.I >= maxCode {
				t.Errorf("%s: %s appears %d+%d times", c.title, v.Name, v.Y.I, v.X.I)
			}
			weight = v.Y.I
		}

//line gbbooks.gw:618

//line gbbooks.gw:632
		names, err := ChapNames(c.title, dir)
		if err != nil || int64(len(names)) != c.chapters+1 {
			t.Fatalf("%s has %d chapters, error %v", c.title, len(names)-1, err)
		}
		if names[0] != "" || names[1] != c.first || names[c.chapters] != c.last {
			t.Errorf("%s has chapters %s to %s", c.title, names[1], names[c.chapters])
		}

//line gbbooks.gw:619
	}
}

//line gbbooks.gw:643
func TestKarenin(t *testing.T) {
	for v := range must(Book("anna", 0, 0, 0, 0, 0, 0, 0, dir)).AllVertices() {
		if v.U.I == 10*36+21 { // \.{AL}
			if v.Name != "Alexey Alexandrovitch Karenin" || v.Z.S != "minister of state" {
				t.Errorf("AL is %s, %s", v.Name, v.Z.S)
			}
			return
		}
	}
	t.Error("AL isn't in the book")
}

//line gbbooks.gw:656
func TestExamples(t *testing.T) {
	g := must(Book("anna", 50, 0, 0, 0, 1, 1, 0, dir))
	h := must(Book("anna", 50, 0, 10, 120, 1, 1, 0, dir))
	for i := range 50 {
		if g.Vertices[i].Name != h.Vertices[i].Name {
			t.Errorf("vertex %d is either %s or %s", i, g.Vertices[i].Name, h.Vertices[i].Name)
		}
	}
	for v := range h.AllVertices() {
		for a := range v.AllArcs() {
			if a.A.I < 10 || a.A.I > 120 || a.A.I != a.Partner.A.I || a.Len != 1 {
				t.Errorf("%s met %s in chapter %d", v.Name, a.Tip.Name, a.A.I)
			}
		}
	}
	if names, _ := ChapNames("anna", dir); names[10] != "1.10" || names[120] != "4.19" {
		t.Errorf("chapters 10 and 120 are %s and %s", names[10], names[120])
	}

//line gbbooks.gw:679
	d, e := must(Book("david", 0, 0, 0, 0, 1, 1, 0, dir)), must(Book("david", 0, 1, 0, 0, 1, 1, 0, dir))
	if e.N != 86 || d.Vertices[0].Name != "David Copperfield" || d.Vertices[1].Name != e.Vertices[0].Name {
		t.Errorf("%d characters remain after the exclusion of %s", e.N, d.Vertices[0].Name)
	}

//line gbbooks.gw:675

//line gbbooks.gw:685
	if _, err := Book("anna", 0, 0, 0, 0, 1000001, 0, 0, dir); err != gbgraph.BadSpecs {
		t.Error("a weight was too large, but the error was", err)
	}
	if _, err := Book("emma", 0, 0, 0, 0, 0, 0, 0, dir); err != gbgraph.EarlyDataFault {
		t.Error("Emma isn't here, but the error was", err)
	}
	if g := must(BiBook("anna", 5, 9, 500, 300, 0, 0, 0, dir)); g.N != 0 {
		t.Error("nothing was selected, but there are", g.N, "vertices")
	}

//line gbbooks.gw:676
}

//line gbbooks.gw:699
func TestBiBook(t *testing.T) {
	g := must(Book("anna", 50, 0, 10, 120, 1, 1, 0, dir))
	h := must(BiBook("anna", 50, 0, 10, 120, 1, 1, 0, dir))
	if h.N != 50+111 || h.N1() != 50 {
		t.Fatalf("%s has %d vertices, %d in the first part", h.ID, h.N, h.N1())
	}
	for i := range h.N {
		v := &h.Vertices[i]
		if i < 50 && v.Name != g.Vertices[i].Name {
			t.Errorf("vertex %d is %s, not %s", i, v.Name, g.Vertices[i].Name)
		}
		degree := int64(0)
		for a := range v.AllArcs() {
			degree++
			if (i < 50) == (h.Index(a.Tip) < 50) {
				t.Errorf("%s is adjacent to %s", v.Name, a.Tip.Name)
			}
		}
		if degree != v.Y.I {
			t.Errorf("%s has degree %d, not %d", v.Name, degree, v.Y.I)
		}
	}
	if s, e := h.Vertices[50].Name, h.Vertices[160].Name; s != "1.10" || e != "4.19" {
		t.Errorf("the chapters go from %s to %s", s, e)
	}
}
