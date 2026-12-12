//line gbgraph.gw:21
package gbgraph

import (
	"fmt"
	"iter"
	"unsafe"
)

//line gbgraph.gw:67
type PanicCode int64

const (
	AllocFault     PanicCode = -1 // a previous memory request failed
	NoRoom         PanicCode = 1  // the current memory request failed
	EarlyDataFault PanicCode = 10 // error detected at beginning of \.{.dat} file
	LateDataFault  PanicCode = 11 // error detected at end of \.{.dat} file
	SyntaxError    PanicCode = 20 // error detected while reading \.{.dat} file
	BadSpecs       PanicCode = 30 // parameter out of range or otherwise disallowed
	VeryBadSpecs   PanicCode = 40 // parameter far out of range or otherwise stupid
	MissingOperand PanicCode = 50 // graph parameter is |nil|
	InvalidOperand PanicCode = 60 // graph parameter doesn't obey assumptions
	Impossible     PanicCode = 90 // ``this can't happen''
)

//line gbgraph.gw:112
type Util struct {
	V *Vertex // pointer to |Vertex|
	A *Arc    // pointer to |Arc|
	G *Graph  // pointer to |Graph|
	S string  // string
	I int64   // integer
}

//line gbgraph.gw:137
type Vertex struct {
	Arcs             *Arc   // linked list of arcs coming out of this vertex
	Name             string // string identifying this vertex symbolically
	U, V, W, X, Y, Z Util   // multipurpose fields
}

//line gbgraph.gw:150
var One = new(Vertex) // the constant 1, disguised as a pointer to a vertex

//line gbgraph.gw:170
type Arc struct {
	Tip     *Vertex // the arc points to this vertex
	Next    *Arc    // another arc pointing from the same vertex
	Len     int64   // length of this arc
	Partner *Arc    // the other arc of an edge, or |nil| if there is none
	A, B    Util    // multipurpose fields
}

//line gbgraph.gw:262
type Graph struct {
	Vertices               []Vertex // the vertex array; its length exceeds |N|
	N                      int64    // total number of vertices
	M                      int64    // total number of arcs
	ID                     string   // GraphBase identification
	UtilTypes              string   // usage of utility fields
	UU, VV, WW, XX, YY, ZZ Util     // multipurpose fields
	arcs                   []*Arc   // all arc records, in order of their creation
	restored               int      // how many of them came from a file
}

//line gbgraph.gw:340
const extraN = 4 // the number of shadow vertices allocated by |NewGraph|

//line gbgraph.gw:378
const idFieldSize = 161 // one more than the maximum length of an |ID|

//line gbgraph.gw:532
const arcsPerBlock = 102

//line gbgraph.gw:660
const (
	hashMult  = 314159    // random multiplier
	hashPrime = 516595003 // the 27182818th prime; it's less than $2^{29}$
)

//line gbgraph.gw:83
func (p PanicCode) Error() string {
	return fmt.Sprintf("gbgraph: panic code %d", int64(p))
}

//line gbgraph.gw:307
func (g *Graph) SetUtilType(k int, c byte) {
	t := []byte(g.UtilTypes)
	t[k] = c
	g.UtilTypes = string(t)
}

//line gbgraph.gw:321
func (g *Graph) N1() int64 { // utility field |UU| may denote size of bipartite first part
	return g.UU.I
}

func (g *Graph) MarkBipartite(n1 int64) {
	g.UU.I = n1
	g.SetUtilType(8, 'I')
}

//line gbgraph.gw:345
func NewGraph(n int64) *Graph {
	return &Graph{
		Vertices:  make([]Vertex, n+extraN, n+2*extraN),
		N:         n,
		ID:        fmt.Sprintf("gb_new_graph(%d)", n),
		UtilTypes: "ZZZZZZZZZZZZZZ",
	}
}

//line gbgraph.gw:365
func (g *Graph) AllocVertex(name string) *Vertex {
	g.Vertices = append(g.Vertices, Vertex{Name: name})
	return &g.Vertices[len(g.Vertices)-1]
}

//line gbgraph.gw:381
func (g *Graph) MakeCompoundID(s1 string, gg *Graph, s2 string) {
	avail := idFieldSize - len(s1) - len(s2)
	if len(gg.ID) < avail {
		g.ID = s1 + gg.ID + s2
	} else {
		g.ID = s1 + gg.ID[:avail-5] + "...)" + s2
	}
}

//line gbgraph.gw:396
func (g *Graph) MakeDoubleCompoundID(s1 string, gg *Graph, s2 string,
	ggg *Graph, s3 string) {
	avail := idFieldSize - len(s1) - len(s2) - len(s3)
	if len(gg.ID)+len(ggg.ID) < avail {
		g.ID = s1 + gg.ID + s2 + ggg.ID + s3
	} else {
		g.ID = s1 + gg.ID[:min(avail/2-5, len(gg.ID))] + "...)" + s2 +
			ggg.ID[:min((avail-9)/2, len(ggg.ID))] + "...)" + s3
	}
}

//line gbgraph.gw:423
func (g *Graph) VirginArc() *Arc {
	a := new(Arc)
	g.arcs = append(g.arcs, a)
	return a
}

//line gbgraph.gw:439
func (g *Graph) NewArc(u, v *Vertex, len int64) {
	a := g.VirginArc()
	a.Tip, a.Next, a.Len = v, u.Arcs, len
	u.Arcs = a
	g.M++
}

//line gbgraph.gw:483
func (g *Graph) NewEdge(u, v *Vertex, len int64) {
	a, b := g.VirginArc(), g.VirginArc() // |a| precedes |b| in the list of all arcs
	a.Partner, b.Partner = b, a
	a.Len, b.Len = len, len
	if g.Index(u) < g.Index(v) {
		a.Tip, a.Next = v, u.Arcs
		b.Tip, b.Next = u, v.Arcs
		u.Arcs, v.Arcs = a, b
	} else {
		b.Tip, b.Next = v, u.Arcs
		u.Arcs = b // do this now in case |u==v|
		a.Tip, a.Next = u, v.Arcs
		v.Arcs = a
	}
	g.M += 2
}

//line gbgraph.gw:515
func (g *Graph) Index(v *Vertex) int64 {
	base := uintptr(unsafe.Pointer(&g.Vertices[0]))
	off := uintptr(unsafe.Pointer(v)) - base
	return int64(off / unsafe.Sizeof(Vertex{}))
}

//line gbgraph.gw:535
func (g *Graph) ArcRecords() []*Arc {
	total := len(g.arcs)
	if r := (total - g.restored) % arcsPerBlock; r != 0 {
		total += arcsPerBlock - r
	}
	records := make([]*Arc, total)
	copy(records, g.arcs)
	return records
}

//line gbgraph.gw:550
func (g *Graph) SetArcStore(arcs []*Arc) {
	g.arcs, g.restored = arcs, len(arcs)
}

//line gbgraph.gw:581
func (g *Graph) AllVertices() iter.Seq[*Vertex] {
	return func(yield func(*Vertex) bool) {
		for i := range g.Vertices[:g.N] {
			if !yield(&g.Vertices[i]) {
				return
			}
		}
	}
}

func (v *Vertex) AllArcs() iter.Seq[*Arc] {
	return func(yield func(*Arc) bool) {
		for a := v.Arcs; a != nil; a = a.Next {
			if !yield(a) {
				return
			}
		}
	}
}

//line gbgraph.gw:638
func (g *Graph) HashIn(v *Vertex) {
	u := g.hashVertex(v.Name)
	v.U.V = u.V.V
	u.V.V = v
}

//line gbgraph.gw:670
func (g *Graph) hashVertex(t string) *Vertex {
	var h int64
	for i := range len(t) {
		h += (h ^ (h >> 1)) + hashMult*int64(t[i])
		for h >= hashPrime {
			h -= hashPrime
		}
	}
	return &g.Vertices[h%g.N]
}

//line gbgraph.gw:688
func (g *Graph) HashLookup(s string) *Vertex {
	if g == nil || g.N <= 0 {
		return nil
	}
	for u := g.hashVertex(s).V.V; u != nil; u = u.U.V {
		if u.Name == s {
			return u
		}
	}
	return nil // not found
}

//line gbgraph.gw:701
func (g *Graph) HashSetup() {
	if g == nil || g.N <= 0 {
		return
	}
	verts := g.Vertices[:g.N]
	for i := range verts {
		verts[i].V.V = nil
	}
	for i := range verts {
		g.HashIn(&verts[i])
	}
	g.SetUtilType(0, 'V')
	g.SetUtilType(1, 'V') // indicate usage of |U.V| and |V.V|
}
