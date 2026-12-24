//line gbraman.gw:81
package gbraman

import (
	"fmt"
	"strconv"

	"github.com/sjnam/go-sgb/gbgraph" // we will use the {\sc GB\_\,GRAPH} data structures
)

//line gbraman.gw:436
type quaternion struct {
	a0, a1, a2, a3 int64 // coefficients of a quaternion
	bar            int64 // the index of the inverse (conjugate) quaternion
}

type generators []quaternion

//line gbraman.gw:506
func (gen *generators) deposit(a, b, c, d int64) { // a solution to $a^2+b^2+c^2+d^2=p$
	k := int64(len(*gen)) // the next available quaternion slot
	if a != 0 {
		*gen = append(*gen, quaternion{a, b, c, d, k + 1}, quaternion{a, -b, -c, -d, k})
	} else {
		*gen = append(*gen, quaternion{a, b, c, d, k})
	}
}

//line gbraman.gw:602
func mod(x, q int64) int64 { // the value of $x\bmod q$, between 0 and |q-1|
	return (x%q + q) % q
}

//line gbraman.gw:749
func linFrac(z int64, // the number being transformed; $q$ represents $\infty$
	m *quaternion, // the coefficients
	qInv []int64) int64 { // reciprocals
	q := qInv[0]           // the modulus
	num, den := m.a0, m.a2 // numerator and denominator
	if z != q {
		num, den = (m.a0*z+m.a1)%q, (m.a2*z+m.a3)%q
	}
	if den == 0 {
		return q
	}
	return (num * qInv[den]) % q
}

//line gbraman.gw:93
func Raman(p int64, // one less than the desired degree; must be prime
	q int64, // size parameter; must be prime and properly related to |typ|
	typ int64, // selector between different possible constructions
	reduce int64) ( // if nonzero, multiple edges and self-loops won't occur
	*gbgraph.Graph, error) {

//line gbraman.gw:117
	if q < 3 || q > 46337 {
		return nil, gbgraph.VeryBadSpecs // |q| is way too small or way too big
	}
	if p < 2 {
		return nil, gbgraph.VeryBadSpecs + 1 // |p| is way too small
	}
	qSqr := make([]int64, q)  // squares
	qSqrt := make([]int64, q) // square roots (or $-1$ if not a quadratic residue)
	qInv := make([]int64, q)  // reciprocals; note that |make| has initialized everything to zero

//line gbraman.gw:131
	for a := int64(1); a < q; a++ {
		qSqrt[a] = -1
	}
	for a, aa := int64(1), int64(1); a < q; a, aa = a+1, (aa+a+a+1)%q {
		qSqr[a] = aa
		qSqrt[aa] = q - a // the smaller square root will survive
		qInv[aa] = -1     // we make |qInv[aa]| nonzero when |aa| can't be a primitive root
	}

//line gbraman.gw:149
	a, aa := int64(2), int64(0)
	for ; ; a++ {
		if qInv[a] == 0 {
			k := int64(1)
			for b := a; b != 1 && k < q; k++ {
				qInv[b] = -1
				aa, b = b, (a*b)%q
			}
			if k >= q {
				return nil, gbgraph.BadSpecs + 1 // |q| is not prime
			}
			if k == q-1 {
				break // good, |a| is the primitive root we seek
			}
		}
	}

//line gbraman.gw:173
	b, bb := a, aa
	for b != bb {
		qInv[b], qInv[bb] = bb, b
		b, bb = (a*b)%q, (aa*bb)%q
	}
	qInv[1] = 1
	qInv[b] = b // at this point |b| must equal |q-1|
	qInv[0] = q

//line gbraman.gw:99

//line gbraman.gw:188
	if p == 2 && (qSqrt[13%q] < 0 || qSqrt[q-2] < 0) {
		return nil, gbgraph.BadSpecs + 2 // improper prime to go with |p==2|
	}
	if p%q == 0 {
		return nil, gbgraph.BadSpecs + 3 // |p| divisible by |q|
	}
	largest, nFactor := int64(4), q-1
	if qSqrt[p%q] > 0 {
		largest, nFactor = 3, (q-1)/2
	}
	if typ == 0 {
		typ = largest
	}

//line gbraman.gw:209
	var n int64
	switch typ {
	case 1:
		n = q + 1
	case 2:
		n = q * (q + 1) / 2
	default:
		if typ != largest {
			return nil, gbgraph.BadSpecs + 4 // wrong type for |p| modulo |q|
		}
		if q > 1289 {
			return nil, gbgraph.BadSpecs + 5 // way too big for types 3, 4
		}
		n = nFactor * q * (q + 1)
	}

//line gbraman.gw:202
	if p >= 0x3fffffff/n {
		return nil, gbgraph.BadSpecs + 6 // $(p+1)n\ge2^{30}$
	}

//line gbraman.gw:100

//line gbraman.gw:266
	newGraph := gbgraph.NewGraph(n) // the graph constructed by |Raman|
	newGraph.ID = fmt.Sprintf("raman(%d,%d,%d,%d)", p, q, typ, reduce)
	newGraph.UtilTypes = "ZZZIIZIZZZZZZZ"
	switch typ {
	case 1:

//line gbraman.gw:282
		newGraph.SetUtilType(4, 'Z')
		for a := range q + 1 {
			v := &newGraph.Vertices[a]
			v.Name = strconv.FormatInt(a, 10)
			v.X.I = a
		}
		newGraph.Vertices[q].Name = "INF"

//line gbraman.gw:272
	case 2:

//line gbraman.gw:295
		k := 0
		for a := range q {
			for aa := a + 1; aa <= q; aa++ {
				v := &newGraph.Vertices[k]
				if aa == q {
					v.Name = fmt.Sprintf("{%d,INF}", a)
				} else {
					v.Name = fmt.Sprintf("{%d,%d}", a, aa)
				}
				v.X.I, v.Y.I = a, aa
				k++
			}
		}

//line gbraman.gw:274
	default:

//line gbraman.gw:321
		newGraph.SetUtilType(5, 'I')
		k := 0
		for c := range q + 1 {
			for b := range q {
				for a := int64(1); a <= nFactor; a++ {
					det := a // the determinant
					if typ == 3 {
						det = qSqr[a]
					}
					v := &newGraph.Vertices[k]
					v.Z.I = c
					if c == q { // second row of matrix is $(0,1)$
						v.X.I, v.Y.I = det, b
						v.Name = fmt.Sprintf("(%d,%d;0,1)", det, b)
					} else { // second row of matrix is $(1,c)$
						v.X.I, v.Y.I = b, (b*c+q-det)%q
						v.Name = fmt.Sprintf("(%d,%d;1,%d)", b, v.Y.I, c)
					}
					k++
				}
			}
		}

//line gbraman.gw:276
	}

//line gbraman.gw:101

//line gbraman.gw:448
	gen := make(generators, 0, p+1) // table of the |p+1| generators
	if p == 2 /*line gbraman.gw:621*/ {
//line gbraman.gw:622
		s := qSqrt[q-2]
		t := (qSqrt[13%q] * s) % q
		gen = append(gen,
			quaternion{1, 0, 0, q - 1, 0},
			quaternion{(2 + s) % q, t, t, (q + 2 - s) % q, 2},
			quaternion{(q + 2 - s) % q, q - t, q - t, (2 + s) % q, 1})
	} else /*line gbraman.gw:449*/ /*line gbraman.gw:477*/ {
//line gbraman.gw:478
		pp := (p >> 1) & 1                                             // 0 if $p\bmod4=1$, \ 1 if $p\bmod4=3$
		for a, sa := 1-pp, p-(1-pp); sa > 0; a, sa = a+2, sa-4*(a+1) { // $|sa|=p-a^2$
			for b, bb := pp, sa-3*pp; bb >= 0; b, bb = b+2, bb-12*(b+1) {
				for c, cc := b, bb; cc >= 0; c, cc = c+2, cc-8*(c+1) {
					for d, aa := c, cc; aa >= 0; d, aa = d+2, aa-4*(d+1) {
						if aa == 0 /*line gbraman.gw:516*/ {
//line gbraman.gw:517
							gen.deposit(a, b, c, d)
							if b != 0 {
								gen.deposit(a, -b, c, d)
								gen.deposit(a, -b, -c, d)
							}
							if c != 0 {
								gen.deposit(a, b, -c, d)
							}
							if b < c /*line gbraman.gw:530*/ {
//line gbraman.gw:531
								gen.deposit(a, c, b, d)
								gen.deposit(a, -c, b, d)
								gen.deposit(a, c, d, b)
								gen.deposit(a, -c, d, b)
								if b != 0 {
									gen.deposit(a, c, -b, d)
									gen.deposit(a, -c, -b, d)
									gen.deposit(a, c, d, -b)
									gen.deposit(a, -c, d, -b)
								}
							} /*line gbraman.gw:525*/
//line gbraman.gw:526
							if c < d /*line gbraman.gw:544*/ {
//line gbraman.gw:545
								gen.deposit(a, b, d, c)
								gen.deposit(a, d, b, c)
								if b != 0 {
									gen.deposit(a, -b, d, c)
									gen.deposit(a, -b, d, -c)
									gen.deposit(a, d, -b, c)
									gen.deposit(a, d, -b, -c)
								}
								if c != 0 {
									gen.deposit(a, b, d, -c)
									gen.deposit(a, d, b, -c)
								}
								if b < c {
									gen.deposit(a, d, c, b)
									gen.deposit(a, d, -c, b)
									if b != 0 {
										gen.deposit(a, d, c, -b)
										gen.deposit(a, d, -c, -b)
									}
								}
							} /*line gbraman.gw:526*/
//line gbraman.gw:527
						} /*line gbraman.gw:483*/
//line gbraman.gw:484
					}
				}
			}
		}

//line gbraman.gw:587
		k := q - 1
		for qSqrt[k] < 0 {
			k-- // find the largest quadratic residue, |k|
		}
		g, h := qSqrt[k], qSqrt[q-1-k]
		for k, m := range gen {
			gen[k].a0 = mod(m.a0+g*m.a1+h*m.a3, q)
			gen[k].a1 = mod(m.a2+g*m.a3-h*m.a1, q)
			gen[k].a2 = mod(-m.a2+g*m.a3-h*m.a1, q)
			gen[k].a3 = mod(m.a0-g*m.a1-h*m.a3, q)
		}

//line gbraman.gw:489
	} /*line gbraman.gw:449*/
//line gbraman.gw:450
	if int64(len(gen)) != p+1 {
		return nil, gbgraph.BadSpecs + 7 // |p| is not prime
	}

//line gbraman.gw:102

//line gbraman.gw:665
	for k := p; k >= 0; k-- {
		kk := gen[k].bar
		if kk > k {
			continue // we assume that |kk==k| or |kk==k-1|
		}
		for j := range n {
			v := &newGraph.Vertices[j] // the current vertex of interest
			var u *gbgraph.Vertex

//line gbraman.gw:708
			m := &gen[k]
			if typ < 3 /*line gbraman.gw:767*/ {
//line gbraman.gw:768
				a := linFrac(v.X.I, m, qInv)
				if typ == 2 {
					aa := linFrac(v.Y.I, m, qInv)
					a, aa = min(a, aa), max(a, aa)
					a = a*(2*q-1-a)/2 + aa - 1
				}
				u = &newGraph.Vertices[a]
			} else /*line gbraman.gw:709*/ {
//line gbraman.gw:710
				a, b, c, d := v.X.I, v.Y.I, int64(1), v.Z.I
				if d == q {
					c, d = 0, 1
				}

//line gbraman.gw:724
				aa := (a*m.a0 + b*m.a2) % q
				bb := (a*m.a1 + b*m.a3) % q
				cc := (c*m.a0 + d*m.a2) % q
				dd := (c*m.a1 + d*m.a3) % q

//line gbraman.gw:715
				f := qInv[dd] // the normalization factor
				if cc != 0 {
					f = qInv[cc]
				}
				a, b, c, d = (f*aa)%q, (f*bb)%q, (f*cc)%q, (f*dd)%q

//line gbraman.gw:730
				det := a // the determinant of the matrix
				if c == 0 {
					d = q
				} else {
					det = mod(a*d-b, q)
					b = a
				}
				if typ == 3 {
					det = qSqrt[det]
				}
				u = &newGraph.Vertices[(d*q+b)*nFactor+det-1]

//line gbraman.gw:721
			}

//line gbraman.gw:674
			if u != v /*line gbraman.gw:682*/ {
//line gbraman.gw:683
				if u.Arcs != nil && u.Arcs.A.I == kk {
					continue // |kk==k| and we've already done this two-cycle
				}
				if reduce != 0 {
					ap := v.Arcs
					for ap != nil && ap.Tip != u {
						ap = ap.Next
					}
					if ap != nil {
						continue // there's already an edge between |u| and |v|
					}
				}
				newGraph.NewEdge(v, u, 1)
				v.Arcs.A.I, u.Arcs.A.I = k, kk
				if ap := v.Arcs.Next; ap != nil && ap.A.I == kk {
					v.Arcs.Next, ap.Next = ap.Next, v.Arcs
					v.Arcs = ap
				} // now the |v.Arcs| list has |ref| fields in order again
			} else /*line gbraman.gw:674*/ if reduce == 0 {
//line gbraman.gw:675
				newGraph.NewEdge(v, v, 1)
				v.Arcs.A.I, v.Arcs.Next.A.I = kk, k // see the remarks above regarding the case |kk==k|
			}
		}
	}

//line gbraman.gw:103
	return newGraph, nil
}
