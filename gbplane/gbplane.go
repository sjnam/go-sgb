//line gbplane.gw:63
package gbplane

import (
	"fmt"
	"strconv"

	"github.com/sjnam/go-sgb/gbflip"  // we will use the {\sc GB\_\,FLIP} routines for random numbers
	"github.com/sjnam/go-sgb/gbgraph" // we will use the {\sc GB\_\,GRAPH} data structures
	"github.com/sjnam/go-sgb/gbmiles" // and we might use {\sc GB\_\,MILES} for mileage data
)

//line gbplane.gw:52
const Infty = 0x10000000 // ``infinite'' length

//line gbplane.gw:510
type arc struct {
	vert *gbgraph.Vertex // |v|, if this arc goes from |u| to |v|
	next *arc            // the arc from |v| that shares a triangle with this one
	inst *node           // instruction to change when the triangle is modified
	mate *arc            // the arc from |v| to |u|
}

//line gbplane.gw:551
type node struct {
	u   *gbgraph.Vertex // first vertex, or |nil| if this is a terminal node
	v   *gbgraph.Vertex // second vertex
	l   *node           // go here if |w| lies to the left of $uv$
	r   *node           // go here if |w| lies to the right of $uv$
	tri *arc            // pointer to the triangle corresponding to a terminal node
}

//line gbplane.gw:268
func intSqrt(x int64) int64 {
	if x <= 0 {
		return 0
	}
	var y, q int64 = 0, 2
	k, m := 25, int64(0x20000000)
	for x < m {
		k, m = k-1, m>>2 // find the range
	}
	if x >= m+m {
		y = 1
	}
	for k > 0 {

//line gbplane.gw:288
		y += y
		if x&m != 0 {
			y++
		}
		m >>= 1
		y += y - q
		if x&m != 0 {
			y++
		}
		q += q
		if y > q {
			y -= q
			q += 2
		} else if y <= 0 {
			q -= 2
			y += q
		}
		m >>= 1
		k--

//line gbplane.gw:282
	}
	return q >> 1
}

//line gbplane.gw:328
func signTest(x1, x2, x3, y1, y2, y3 int64) int64 { return x1*y1 + x2*y2 + x3*y3 }

//line gbplane.gw:458
func ff(t, u, v, w *gbgraph.Vertex) int64 {
	wx, wy := w.X.I, w.Y.I       // $x_w$, $y_w$
	tx, ty := t.X.I-wx, t.Y.I-wy // $x_t-x_w$, $y_t-y_w$
	ux, uy := u.X.I-wx, u.Y.I-wy // $x_u-x_w$, $y_u-y_w$
	vx, vy := v.X.I-wx, v.Y.I-wy // $x_v-x_w$, $y_v-y_w$
	return signTest(ux-tx, vx-ux, tx-vx, vx*vx+vy*vy, tx*tx+ty*ty, ux*ux+uy*uy)
}

func gg(t, u, v, w *gbgraph.Vertex) int64 {
	wx, wy := w.X.I, w.Y.I       // $x_w$, $y_w$
	tx, ty := t.X.I-wx, t.Y.I-wy // $x_t-x_w$, $y_t-y_w$
	ux, uy := u.X.I-wx, u.Y.I-wy // $x_u-x_w$, $y_u-y_w$
	vx, vy := v.X.I-wx, v.Y.I-wy // $x_v-x_w$, $y_v-y_w$
	return signTest(uy-ty, vy-uy, ty-vy, vx*vx+vy*vy, tx*tx+ty*ty, ux*ux+uy*uy)
}

func hh(t, u, v, w *gbgraph.Vertex) int64 {
	return (u.X.I - t.X.I) * (v.Y.I - w.Y.I)
}

func jj(t, u, v, w *gbgraph.Vertex) int64 {
	vx, wy := v.X.I, w.Y.I
	return (u.X.I-vx)*(u.X.I-vx) + (u.Y.I-wy)*(u.Y.I-wy) -
		(t.X.I-vx)*(t.X.I-vx) - (t.Y.I-wy)*(t.Y.I-wy)
}

//line gbplane.gw:356
func ccw(u, v, w *gbgraph.Vertex) bool {
	wx, wy := w.X.I, w.Y.I // $x_w$, $y_w$
	det := (u.X.I-wx)*(v.Y.I-wy) - (u.Y.I-wy)*(v.X.I-wx)
	if det == 0 {
		det = 1
		if u.Z.I > v.Z.I {
			u, v, det = v, u, -det
		}
		if v.Z.I > w.Z.I {
			v, w, det = w, v, -det
		}
		if u.Z.I > v.Z.I {
			u, v, det = v, u, -det
		}
		if u.X.I > v.X.I || (u.X.I == v.X.I && (u.Y.I > v.Y.I || (u.Y.I == v.Y.I &&
			(w.X.I > u.X.I || (w.X.I == u.X.I && w.Y.I >= u.Y.I))))) {
			det = -det
		}
	}
	return det > 0
}

//line gbplane.gw:395
func incircle(t, u, v, w *gbgraph.Vertex) bool {
	wx, wy := w.X.I, w.Y.I       // $x_w$, $y_w$
	tx, ty := t.X.I-wx, t.Y.I-wy // $x_t-x_w$, $y_t-y_w$
	ux, uy := u.X.I-wx, u.Y.I-wy // $x_u-x_w$, $y_u-y_w$
	vx, vy := v.X.I-wx, v.Y.I-wy // $x_v-x_w$, $y_v-y_w$
	det := signTest(tx*uy-ty*ux, ux*vy-uy*vx, vx*ty-vy*tx,
		vx*vx+vy*vy, tx*tx+ty*ty, ux*ux+uy*uy)
	if det == 0 {

//line gbplane.gw:410
		det = 1
		if t.Z.I > u.Z.I {
			t, u, det = u, t, -det
		}
		if v.Z.I > w.Z.I {
			v, w, det = w, v, -det
		}
		if t.Z.I > v.Z.I {
			t, v, det = v, t, -det
		}
		if u.Z.I > w.Z.I {
			u, w, det = w, u, -det
		}
		if u.Z.I > v.Z.I {
			u, v, det = v, u, -det
		}

//line gbplane.gw:404

//line gbplane.gw:445
		for _, dd := range []int64{
			ff(t, u, v, w), gg(t, u, v, w), ff(u, t, w, v), gg(u, t, w, v),
			ff(v, w, t, u), gg(v, w, t, u), hh(t, u, v, w), jj(t, u, v, w),
			hh(v, t, u, w), jj(v, t, u, w), jj(t, w, u, v)} {
			if dd != 0 { // the first nonzero value decides
				if dd < 0 {
					det = -det
				}
				break
			}
		}

//line gbplane.gw:405
	}
	return det > 0
}

//line gbplane.gw:754
func flip(c, d, e *arc, tpp, p *gbgraph.Vertex, xp, xpp *node) {
	ep, cp := e.next, c.next
	cpp := cp.next
	e.next, c.next, cpp.next = c, cpp, e
	e.inst, c.inst, cpp.inst = xp, xp, xp
	c.vert = p
	d.next, ep.next, cp.next = ep, cp, d
	d.inst, ep.inst, cp.inst = xpp, xpp, xpp
	d.vert = tpp
}

//line gbplane.gw:219
func Delaunay(g *gbgraph.Graph, // vertices in the plane
	f func(u, v *gbgraph.Vertex)) { // procedure that absorbs the triangulated edges
	if g.N < 2 {
		return // no edges unless there are at least 2 vertices
	}

//line gbplane.gw:526
	arcBlock := make([]arc, 6*g.N-6)
	for i := range arcBlock {
		arcBlock[i].mate = &arcBlock[len(arcBlock)-1-i]
	}
	nextArc := 0 // the first arc record that hasn't yet been used

//line gbplane.gw:579
	root := new(node) // start here to locate a vertex in its triangle

//line gbplane.gw:586
	u, v := &g.Vertices[0], &g.Vertices[1]
	uv, vinf, infu := &arcBlock[0], &arcBlock[1], &arcBlock[2]
	vu, infv, uinf := uv.mate, vinf.mate, infu.mate
	root.u, root.v = u, v
	root.l, root.r = &node{tri: vinf}, &node{tri: uinf}
	uv.vert, uv.next, uv.inst = v, vinf, root.l
	vinf.next, vinf.inst = infu, root.l
	infu.vert, infu.next, infu.inst = u, uv, root.l
	vu.vert, vu.next, vu.inst = u, uinf, root.r
	uinf.next, uinf.inst = infv, root.r
	infv.vert, infv.next, infv.inst = v, vu, root.r
	nextArc += 3

//line gbplane.gw:608
	for i := int64(2); i < g.N; i++ {
		p := &g.Vertices[i]

//line gbplane.gw:619
		x := root
		for x.u != nil {
			if ccw(x.u, x.v, p) {
				x = x.l
			} else {
				x = x.r
			}
		}
		a := x.tri // terminal node points to the arc we want

//line gbplane.gw:611

//line gbplane.gw:656
		b := a.next
		c := b.next
		q, r, s := a.vert, b.vert, c.vert

//line gbplane.gw:674
		pq, pr, ps := &arcBlock[nextArc], &arcBlock[nextArc+1], &arcBlock[nextArc+2]
		qp, rp, sp := pq.mate, pr.mate, ps.mate
		nextArc += 3
		y, yp, ypp := &node{tri: c}, &node{tri: a}, &node{tri: pq}
		pq.vert, pr.vert, ps.vert = q, r, s
		qp.vert, rp.vert, sp.vert = p, p, p
		pr.next, c.next, sp.next = c, sp, pr // $\Delta prs$
		pr.inst, c.inst, sp.inst = y, y, y
		ps.next, a.next, qp.next = a, qp, ps // $\Delta psq$
		ps.inst, a.inst, qp.inst = yp, yp, yp
		pq.next, b.next, rp.next = b, rp, pq // $\Delta pqr$
		pq.inst, b.inst, rp.inst = ypp, ypp, ypp

//line gbplane.gw:660
		if q == nil /*line gbplane.gw:699*/ {
//line gbplane.gw:700
			xp := &node{u: s, v: p, l: y, r: yp}
			*x = node{u: r, v: p, l: ypp, r: xp}
			d := a.mate.next
			t := d.vert
			for t != r && ccw(p, s, t) {
				xpp := &node{tri: d}
				xp.r = d.inst
				xp = d.inst
				*xp = node{u: t, v: p, l: xpp, r: yp}
				aa := a.mate
				flip(a, aa, d, t, p, xpp, yp)
				a = aa.next
				d = a.mate.next
				s, t = t, d.vert
				yp.tri = a
			}
			xp = &node{tri: d.next}
			*d.inst = node{u: s, v: p, l: xp, r: yp}
			d.inst, d.next.inst, d.next.next.inst = xp, xp, xp
			r = s // this value of |r| shortens the exploration step that follows
		} else /*line gbplane.gw:660*/ {
//line gbplane.gw:661
			*x = node{u: r, v: p,
				l: &node{u: q, v: p, l: yp, r: ypp}, // instruction $x''$ above
				r: &node{u: s, v: p, l: y, r: yp}}   // instruction $x'$ above
		}

//line gbplane.gw:612

//line gbplane.gw:728
		for {
			d := c.mate
			e := d.next
			t, tp, tpp := d.vert, c.vert, e.vert
			if tpp != nil && incircle(tpp, tp, t, p) { // triangle $tt''t'$ no longer Delaunay
				xp, xpp := &node{tri: e}, &node{tri: d}
				*c.inst = node{u: tpp, v: p, l: xp, r: xpp}
				*d.inst = node{u: tpp, v: p, l: xp, r: xpp}
				flip(c, d, e, tpp, p, xp, xpp)
				c = e
			} else if tp == r {
				break
			} else {
				c = c.next.mate.next
			}
		}

//line gbplane.gw:613
	}

//line gbplane.gw:225

//line gbplane.gw:533
	for i := range nextArc {
		f(arcBlock[i].vert, arcBlock[i].mate.vert)
	}

//line gbplane.gw:226
}

//line gbplane.gw:82
func Plane(n int64, // number of vertices desired
	xRange, yRange int64, // upper bounds on rectangular coordinates
	extend bool, // should a point at infinity be included?
	prob int64, // probability of rejecting a Delaunay edge
	seed int64) (*gbgraph.Graph, error) { // random number seed
	rng := gbflip.New(seed)
	if xRange < 0 || yRange < 0 || xRange > 16384 || yRange > 16384 {
		return nil, gbgraph.BadSpecs // range too large
	}
	if n < 2 {
		return nil, gbgraph.VeryBadSpecs // don't make |n| so small, you fool
	}
	if xRange == 0 {
		xRange = 16384 // default
	}
	if yRange == 0 {
		yRange = 16384 // default
	}

//line gbplane.gw:122
	newGraph := gbgraph.NewGraph(n) // the graph constructed by |Plane|

//line gbplane.gw:139
	ext := 0                      // the value of |extend|, as it appears in the |ID|
	var infVertex *gbgraph.Vertex // pointer to the vertex $\infty$, or |nil|
	if extend {
		ext = 1
		newGraph.AllocVertex("")
		infVertex = &newGraph.Vertices[newGraph.N]
		infVertex.Name = "INF"
		infVertex.X.I, infVertex.Y.I, infVertex.Z.I = -1, -1, -1
	}

//line gbplane.gw:124
	newGraph.ID = fmt.Sprintf("plane(%d,%d,%d,%d,%d,%d)", n, xRange, yRange, ext, prob, seed)
	newGraph.UtilTypes = "ZZZIIIZZZZZZZZ"
	for k := range n {
		v := &newGraph.Vertices[k]
		v.X.I = rng.Unif(xRange)
		v.Y.I = rng.Unif(yRange)
		v.Z.I = rng.Next()/n*n + k
		v.Name = strconv.FormatInt(k, 10)
	}

//line gbplane.gw:101

//line gbplane.gw:233
	Delaunay(newGraph, func(u, v *gbgraph.Vertex) {
		if rng.Next()>>15 < prob {
			return
		}
		if u != nil && v != nil {
			dx, dy := u.X.I-v.X.I, u.Y.I-v.Y.I
			newGraph.NewEdge(u, v, intSqrt(dx*dx+dy*dy))
		} else if extend /*line gbplane.gw:244*/ {
//line gbplane.gw:245
			if u == nil {
				newGraph.NewEdge(infVertex, v, Infty)
			} else {
				newGraph.NewEdge(u, infVertex, Infty)
			}
		} /*line gbplane.gw:240*/
//line gbplane.gw:241
	})

//line gbplane.gw:102
	if extend {
		newGraph.N++ // make the ``infinite'' vertex legitimate
	}
	return newGraph, nil
}

//line gbplane.gw:805
func PlaneMiles(n int64, // number of vertices desired
	northWeight int64, // coefficient of latitude in the weight function
	westWeight int64, // coefficient of longitude in the weight function
	popWeight int64, // coefficient of population in the weight function
	extend bool, // should a point at infinity be included?
	prob int64, // probability of rejecting a Delaunay edge
	seed int64, // random number seed
	dir string) (*gbgraph.Graph, error) {
	rng := gbflip.New(seed)

//line gbplane.gw:833
	newGraph, dist, err := gbmiles.MilesRNGDist(n, northWeight, westWeight, popWeight,
		1, 0, seed, rng, dir)
	if err != nil {
		return nil, err // |MilesRNGDist| has explained the problem
	}
	n = newGraph.N // compute true number of vertices

//line gbplane.gw:139
	ext := 0                      // the value of |extend|, as it appears in the |ID|
	var infVertex *gbgraph.Vertex // pointer to the vertex $\infty$, or |nil|
	if extend {
		ext = 1
		newGraph.AllocVertex("")
		infVertex = &newGraph.Vertices[newGraph.N]
		infVertex.Name = "INF"
		infVertex.X.I, infVertex.Y.I, infVertex.Z.I = -1, -1, -1
	}

//line gbplane.gw:840
	newGraph.ID = fmt.Sprintf("plane_miles(%d,%d,%d,%d,%d,%d,%d)",
		n, northWeight, westWeight, popWeight, ext, prob, seed)

//line gbplane.gw:815

//line gbplane.gw:847
	Delaunay(newGraph, func(u, v *gbgraph.Vertex) {
		if rng.Next()>>15 < prob {
			return
		}
		if u != nil && v != nil {
			newGraph.NewEdge(u, v, dist[gbmiles.MaxN*u.Z.I+v.Z.I])
		} else if extend /*line gbplane.gw:244*/ {
//line gbplane.gw:245
			if u == nil {
				newGraph.NewEdge(infVertex, v, Infty)
			} else {
				newGraph.NewEdge(u, infVertex, Infty)
			}
		} /*line gbplane.gw:853*/
//line gbplane.gw:854
	})

//line gbplane.gw:816
	if extend {
		newGraph.N++ // make the ``infinite'' vertex legitimate
	}
	return newGraph, nil
}
