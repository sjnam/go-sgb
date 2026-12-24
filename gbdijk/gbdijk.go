//line gbdijk.gw:62
package gbdijk

import (
	"fmt"
	"io"

	"github.com/sjnam/go-sgb/gbgraph" // the standard GraphBase data structures
)

//line gbdijk.gw:152
type PriorityQueue interface {
	Init(d int64)                       // create an empty priority queue for |Dijkstra|
	Enqueue(v *gbgraph.Vertex, d int64) // insert a new element in the priority queue
	Requeue(v *gbgraph.Vertex, d int64) // decrease the key of an element in the queue
	DelMin() *gbgraph.Vertex            // remove an element with smallest key
}

//line gbdijk.gw:345
type dlist struct {
	head gbgraph.Vertex // list-head element that is always present
}

//line gbdijk.gw:410
type list128 struct {
	head      [128]gbgraph.Vertex // list-head elements that are always present
	masterKey int64               // smallest key that may be present in the priority queue
}

//line gbdijk.gw:164
func Dijkstra(uu, vv *gbgraph.Vertex, // the starting point and the ending point
	gg *gbgraph.Graph, // the graph they belong to
	hh func(*gbgraph.Vertex) int64, // heuristic function
	pq PriorityQueue, trace io.Writer) int64 {
	hasHH := hh != nil // will nontrivial |hh| values be used?
	if hh == nil {
		hh = func(*gbgraph.Vertex) int64 { return 0 } // change to default heuristic
	}
	if pq == nil {
		pq = NewDList()
	}

//line gbdijk.gw:193
	for v := range gg.AllVertices() {
		v.Y.V = nil
	}
	uu.Y.V = uu
	uu.Z.I = 0
	uu.X.I = hh(uu)
	pq.Init(0) // make the priority queue empty

//line gbdijk.gw:176
	t := uu // current vertex of interest
	if trace != nil /*line gbdijk.gw:231*/ {
//line gbdijk.gw:232
		fmt.Fprintf(trace, "Distances from %s", uu.Name)
		if hasHH {
			fmt.Fprintf(trace, " [%d]", uu.X.I)
		}
		fmt.Fprint(trace, ":\n")
	} /*line gbdijk.gw:177*/
//line gbdijk.gw:178
	for t != vv {

//line gbdijk.gw:205
		d := t.Z.I - t.X.I
		for a := range t.AllArcs() { // |a| is an arc leading from |t|
			v := a.Tip        // a vertex adjacent to |t|
			if v.Y.V != nil { // |v| has already been seen
				dd := d + a.Len + v.X.I
				if dd < v.Z.I {
					v.Y.V = t
					pq.Requeue(v, dd) // we found a better way to get there
				}
			} else { // |v| hasn't been seen before
				v.X.I = hh(v)
				v.Y.V = t
				pq.Enqueue(v, d+a.Len+v.X.I)
			}
		}

//line gbdijk.gw:180
		t = pq.DelMin()
		if t == nil {
			return -1 // if the queue becomes empty, there's no way to get to |vv|
		}
		if trace != nil /*line gbdijk.gw:240*/ {
//line gbdijk.gw:241
			fmt.Fprintf(trace, " %d to %s", t.Z.I-t.X.I+uu.X.I, t.Name)
			if hasHH {
				fmt.Fprintf(trace, " [%d]", t.X.I)
			}
			fmt.Fprintf(trace, " via %s\n", t.Y.V.Name)
		} /*line gbdijk.gw:184*/
//line gbdijk.gw:185
	}
	return vv.Z.I - vv.X.I + uu.X.I // true distance from |uu| to |vv|
}

//line gbdijk.gw:260
func PrintResult(vv *gbgraph.Vertex, out io.Writer) { // |vv| is the ending vertex
	if vv.Y.V == nil {
		fmt.Fprintf(out, "Sorry, %s is unreachable.\n", vv.Name)
		return
	}

//line gbdijk.gw:271
	var t *gbgraph.Vertex
	p := vv
	for { // pop an item from |p| to |t|
		q := p.Y.V
		p.Y.V = t
		t = p
		p = q
		if t == p {
			break // the loop stops with |t==p && p==uu|
		}
	}

//line gbdijk.gw:266

//line gbdijk.gw:284
	for s := t; s != nil; s = s.Y.V {
		fmt.Fprintf(out, "%10d %s\n", s.Z.I-s.X.I+p.X.I, s.Name)
	}

//line gbdijk.gw:267

//line gbdijk.gw:289
	t = p
	for { // pop an item from |t| to |p|
		q := t.Y.V
		t.Y.V = p
		p = t
		t = q
		if p == vv {
			break
		}
	}

//line gbdijk.gw:268
}

//line gbdijk.gw:308
func llink(v *gbgraph.Vertex) *gbgraph.Vertex { return v.V.V }

//line gbdijk.gw:309
func rlink(v *gbgraph.Vertex) *gbgraph.Vertex { return v.W.V }

//line gbdijk.gw:310
func setLlink(v, x *gbgraph.Vertex) { v.V.V = x }

//line gbdijk.gw:311
func setRlink(v, x *gbgraph.Vertex) { v.W.V = x }

//line gbdijk.gw:320
func insertRight(t, v *gbgraph.Vertex) { // put |v| between |t| and its |rlink|
	r := rlink(t)
	setLlink(v, t)
	setRlink(v, r)
	setLlink(r, v)
	setRlink(t, v)
}

func insertLeft(u, v *gbgraph.Vertex) { // put |v| between |u| and its |llink|
	l := llink(u)
	setLlink(v, l)
	setRlink(l, v)
	setRlink(v, u)
	setLlink(u, v)
}

func unlink(v *gbgraph.Vertex) { // remove |v|
	setRlink(llink(v), rlink(v))
	setLlink(rlink(v), llink(v))
}

//line gbdijk.gw:350
func NewDList() PriorityQueue { return new(dlist) } // create an empty dlist

func (q *dlist) Init(d int64) {
	h := &q.head
	setLlink(h, h)
	setRlink(h, h)
	h.Z.I = d - 1 // a value guaranteed to be smaller than any actual key
}

//line gbdijk.gw:369
func (q *dlist) Enqueue(v *gbgraph.Vertex, d int64) {
	t := llink(&q.head)
	v.Z.I = d
	for d < t.Z.I {
		t = llink(t)
	}
	insertRight(t, v)
}

//line gbdijk.gw:379
func (q *dlist) Requeue(v *gbgraph.Vertex, d int64) {
	t := llink(v)
	unlink(v)
	v.Z.I = d // we assume that the new |dist| is smaller than it was before
	for d < t.Z.I {
		t = llink(t)
	}
	insertRight(t, v)
}

//line gbdijk.gw:390
func (q *dlist) DelMin() *gbgraph.Vertex {
	h := &q.head
	t := rlink(h)
	if t == h {
		return nil
	}
	unlink(t)
	return t
}

//line gbdijk.gw:416
func NewList128() PriorityQueue { return new(list128) }

func (q *list128) Init(d int64) {
	q.masterKey = d
	for i := range q.head {
		u := &q.head[i]
		setLlink(u, u)
		setRlink(u, u)
	}
}

//line gbdijk.gw:431
func (q *list128) DelMin() *gbgraph.Vertex {
	for d := q.masterKey; d < q.masterKey+128; d++ {
		u := &q.head[d&0x7f] // that's |d%128|
		t := rlink(u)
		if t != u { // we found a nonempty list with minimum key
			q.masterKey = d
			unlink(t)
			return t // incidentally, |t.Z.I==d|
		}
	}
	return nil // all 128 lists are empty
}

//line gbdijk.gw:445
func (q *list128) Enqueue(v *gbgraph.Vertex, d int64) {
	v.Z.I = d
	insertLeft(&q.head[d&0x7f], v)
}

//line gbdijk.gw:463
func (q *list128) Requeue(v *gbgraph.Vertex, d int64) {
	unlink(v)
	v.Z.I = d // the new |dist| is smaller than it was before
	insertLeft(&q.head[d&0x7f], v)
	if d < q.masterKey {
		q.masterKey = d // not needed for Dijkstra's algorithm
	}
}
