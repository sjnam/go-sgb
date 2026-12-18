//line gbmiles.gw:445
package gbmiles

import (
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

const dataDir = "../data"

func TestPopulationOrder(t *testing.T) {
	g, err := Miles(100, 0, 0, 1, 0, 0, 0, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if g.ID != "miles(100,0,0,1,0,99,0)" { // notice that |maxDegree| has been changed
		t.Errorf("ID = %q", g.ID)
	}
	if g.UtilTypes != "ZZIIIIZZZZZZZZ" {
		t.Errorf("UtilTypes = %q", g.UtilTypes)
	}
	for i, w := range []struct {
		name string
		pop  int64
	}{
		{"San Diego, CA", 875538},
		{"San Antonio, TX", 786023},
		{"San Francisco, CA", 678974},
		{"Washington, DC", 638432},
	} {
		if v := &g.Vertices[i]; v.Name != w.name || v.W.I != w.pop {
			t.Errorf("Vertex %d is %s (%d), not %s (%d)", i, v.Name, v.W.I, w.name, w.pop)
		}
	}
}

//line gbmiles.gw:485
func completeGraph(t *testing.T) *gbgraph.Graph {
	g, err := Miles(0, 0, 0, 0, 0, 0, 0, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestCompleteGraph(t *testing.T) {
	g := completeGraph(t)
	if g.N != 128 {
		t.Fatalf("%d vertices, not 128", g.N)
	}
	if g.M != 2*8128 {
		t.Errorf("%d arcs, not %d", g.M, 2*8128)
	}
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			if a.Len <= 0 {
				t.Fatalf("The length of an arc is %d", a.Len)
			}
			if a.Len != a.Partner.Len {
				t.Fatalf("The arcs of an edge have lengths %d and %d", a.Len, a.Partner.Len)
			}
		}
	}
}

//line gbmiles.gw:516
func TestKnownDistance(t *testing.T) {
	g := completeGraph(t)
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			if v.Name == "Worcester, MA" && a.Tip.Name == "Youngstown, OH" {
				if a.Len != 604 {
					t.Errorf("From Worcester to Youngstown it is %d miles, not 604", a.Len)
				}
				return
			}
		}
	}
	t.Error("There's no edge between Worcester and Youngstown")
}

//line gbmiles.gw:534
func TestTriangleInequality(t *testing.T) {
	g := completeGraph(t)
	var d [MaxN][MaxN]int64 // the distances between vertices
	for u := range g.N {
		for a := range g.Vertices[u].AllArcs() {
			d[u][g.Index(a.Tip)] = a.Len
		}
	}
	for u := range g.N {
		for v := range g.N {
			for w := range g.N {
				if d[u][v]+d[v][w] < d[u][w] {
					t.Fatalf("It's shorter to go from %s to %s via %s",
						g.Vertices[u].Name, g.Vertices[w].Name, g.Vertices[v].Name)
				}
			}
		}
	}
}

//line gbmiles.gw:558
func TestMutualNearest(t *testing.T) {
	g, err := Miles(50, 0, 0, 0, 0, 1, 0, dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if g.ID != "miles(50,0,0,0,0,1,0)" {
		t.Errorf("ID = %q", g.ID)
	}
	for v := range g.AllVertices() {
		if v.Arcs != nil && v.Arcs.Next != nil {
			t.Errorf("%s has more than one neighbor", v.Name)
		}
	}
	if g.M == 0 {
		t.Error("There are no edges at all")
	}
}

//line gbmiles.gw:580
func TestCoordinateRanges(t *testing.T) {
	g := completeGraph(t)
	minX, maxX, minY, maxY := int64(9999), int64(-1), int64(9999), int64(-1)
	for v := range g.AllVertices() {
		minX, maxX = min(minX, v.X.I), max(maxX, v.X.I)
		minY, maxY = min(minY, v.Y.I), max(maxY, v.Y.I)
		if v.Z.I < 0 || v.Z.I >= MaxN {
			t.Errorf("The index number of %s is %d", v.Name, v.Z.I)
		}
	}
	if minX != 0 || maxX != 5132 || minY != 0 || maxY != 3555 {
		t.Errorf("The coordinates satisfy %d<=x<=%d, %d<=y<=%d", minX, maxX, minY, maxY)
	}
}

//line gbmiles.gw:598
func TestMilesBadSpecs(t *testing.T) {
	if _, err := Miles(10, 200000, 0, 0, 0, 0, 0, dataDir); err != gbgraph.BadSpecs {
		t.Errorf("The error is %v, not BadSpecs", err)
	}
	if _, err := Miles(10, 0, 0, 200, 0, 0, 0, dataDir); err != gbgraph.BadSpecs {
		t.Errorf("The error is %v, not BadSpecs", err)
	}
}
