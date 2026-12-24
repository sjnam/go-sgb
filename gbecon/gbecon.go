//line gbecon.gw:182
package gbecon

import (
	"fmt"
	"path/filepath"

	"github.com/sjnam/go-sgb/gbflip"  // we will use the {\sc GB\_\,FLIP} routines for random numbers
	"github.com/sjnam/go-sgb/gbgraph" // and of course we'll use the {\sc GB\_\,GRAPH} data structures
	"github.com/sjnam/go-sgb/gbio"    // we will use the {\sc GB\_\,IO} routines for input
)

//line gbecon.gw:137
const (
	maxN   = 81       // maximum number of vertices in constructed graph
	normN  = maxN - 2 // the number of normal SIC sectors
	adjSec = maxN - 1 // code number for the \.{Adjustments} sector
)

//line gbecon.gw:245
type node struct { // records for micro- and macro-sectors
	lchild, rchild *node           // pointers to the children of a macro-sector
	title          string          // |"Sector name"|
	table          [maxN + 1]int64 // outputs from this sector
	total          int64           // total input to this sector ($=$ total output)
	thresh         int64           // |flow| must exceed |thresh| in arcs to this sector
	SIC            int64           // SIC code number; initially zero in macro-sectors
	tag            int64           // 1 if this node will be a vertex in the graph
	link           *node           // next smallest unexplored sector
	sicList        *gbgraph.Arc    // first item on list of SIC codes
}

//line gbecon.gw:195
func Econ(n int64, // number of vertices desired
	omit int64, // number of special vertices to omit
	threshold int64, // minimum per-64K-age in arcs leading in
	seed int64, // random number seed
	dir string) (*gbgraph.Graph, error) {
	rng := gbflip.New(seed)

//line gbecon.gw:213
	if omit < 0 || omit > 2 {
		omit = 2
	}
	if n <= 0 || n > maxN-omit {
		n = maxN - omit
	} else if n+omit < 3 {
		omit = 3 - n // we need at least one normal sector
	}
	if threshold < 0 || threshold > 65536 {
		threshold = 65536
	}

//line gbecon.gw:202

//line gbecon.gw:226
	newGraph := gbgraph.NewGraph(n) // the graph constructed by |Econ|
	newGraph.ID = fmt.Sprintf("econ(%d,%d,%d,%d)", n, omit, threshold, seed)
	newGraph.UtilTypes = "ZZZZIAIZZZZZZZ"

//line gbecon.gw:203

//line gbecon.gw:265
	df, err := gbio.Open(filepath.Join(dir, "econ.dat"))
	if err != nil {
		return nil, gbgraph.EarlyDataFault // couldn't open |"econ.dat"| using GraphBase conventions
	}
	defer df.RawClose() // this has no effect if we succeed
	var (
		nodeBlock [2*maxN - 3]node // array of nodes, specifies the tree in preorder
		nodeIndex [maxN + 1]*node  // which node has a given SIC code
	)

//line gbecon.gw:297
	var stack []*node // macro-sectors whose |rchild| isn't yet known
	for i := range 2*normN - 1 {
		p := &nodeBlock[i]
		if p.title = df.String(':'); len(p.title) > 43 {
			return nil, gbgraph.SyntaxError // sector name too long
		}
		if df.Char() != ':' {
			return nil, gbgraph.SyntaxError + 1 // missing colon
		}
		c := df.Number(10)
		p.SIC = c
		if c == 0 { // macro-sector
			p.lchild = &nodeBlock[i+1]
			stack = append(stack, p) // we'll know |rchild| later
		} else { // micro-sector; the next node will be somebody's right child

//line gbecon.gw:322
			if c > normN {
				return nil, gbgraph.SyntaxError + 4 // no such SIC code
			}
			nodeIndex[c] = p
			if top := len(stack) - 1; top >= 0 {
				stack[top].rchild = &nodeBlock[i+1]
				stack = stack[:top]
			} else if i < 2*normN-2 {
				return nil, gbgraph.SyntaxError + 3 // tree malformed
			}

//line gbecon.gw:313
		}
		if df.Char() != '\n' {
			return nil, gbgraph.SyntaxError + 2 // garbage on the line
		}
		df.NextLine()
	}

//line gbecon.gw:334
	if len(stack) > 0 {
		return nil, gbgraph.SyntaxError + 3 // tree malformed
	}
	for k := 1; k <= normN; k++ {
		if nodeIndex[k] == nil {
			return nil, gbgraph.SyntaxError + 4 // SIC code not mentioned in the tree
		}
	}
	adjustments, users := &nodeBlock[2*normN-1], &nodeBlock[2*normN]
	adjustments.title, adjustments.SIC = "Adjustments", adjSec
	users.title = "Users"
	nodeIndex[adjSec], nodeIndex[maxN] = adjustments, users

//line gbecon.gw:275
	for k := 1; k <= maxN; k++ /*line gbecon.gw:358*/ {
//line gbecon.gw:359
		if df.Char() != '\n' {
			return nil, gbgraph.SyntaxError + 5 // blank line missing between rows
		}
		df.NextLine()
		p := nodeIndex[k]
		s := int64(0) // row sum
		for j := 1; j < maxN; j++ {
			x := df.Number(10) // entry read from \.{econ.dat}
			p.table[j] = x
			s += x
			nodeIndex[j].total += x
			if j%10 == 0 {
				if df.Char() != '\n' {
					return nil, gbgraph.SyntaxError + 6 // out of synch in input file
				}
				df.NextLine()
			} else if df.Char() != ',' {
				return nil, gbgraph.SyntaxError + 7 // missing comma after entry
			}
		}
		p.table[maxN] = s // sum of |table[1]| through |table[80]|
	} /*line gbecon.gw:275*/

//line gbecon.gw:204

//line gbecon.gw:389
	l := n + omit - 2 // the number of leaves in the desired subtree
	if l == normN /*line gbecon.gw:396*/ {
//line gbecon.gw:397
		for k := 1; k <= normN; k++ {
			nodeIndex[k].tag = 1
		}
	} else /*line gbecon.gw:390*/ if seed != 0 /*line gbecon.gw:481*/ {
//line gbecon.gw:482
		nodeBlock[0].tag = l
		for i := 2*normN - 2; i > 0; i-- { // bottom up, except root
			if p := &nodeBlock[i]; p.rchild != nil /*line gbecon.gw:506*/ {
//line gbecon.gw:507
				pl, pr := p.lchild, p.rchild
				p.table[1], p.table[2] = 1, 1 // $T(1)$ and $T(2)$ are always 1
				if pl.rchild == nil {         // left child is a leaf
					if pr.rchild == nil {
						p.table[0] = 2 // and so is the right child
					} else { // no, it isn't
						copy(p.table[3:], pr.table[2:pr.table[0]+1])
						p.table[0] = pr.table[0] + 1
					}
				} else if pr.rchild == nil { // right child is a leaf
					copy(p.table[3:], pl.table[2:pl.table[0]+1])
					p.table[0] = pl.table[0] + 1
				} else { // neither child is a leaf

//line gbecon.gw:529
					p.table[2] = 0
					for j := pl.table[0]; j > 0; j-- {
						for k := pr.table[0]; k > 0; k-- {
							p.table[j+k] += pl.table[j] * pr.table[k]
						}
					}

//line gbecon.gw:521
					p.table[0] = pl.table[0] + pr.table[0]
				}
			} /*line gbecon.gw:484*/
//line gbecon.gw:485
		}
		for i := range 2*normN - 1 { // top down, from root
			if p := &nodeBlock[i]; p.tag > 1 {
				l, pl, pr := p.tag, p.lchild, p.rchild
				if pl.rchild == nil {
					pl.tag, pr.tag = 1, l-1
				} else if pr.rchild == nil {
					pl.tag, pr.tag = l-1, 1
				} else {

//line gbecon.gw:541
					term := func(k int64) int64 { return pl.table[k] * pr.table[l-k] }
					first := max(1, l-pr.table[0])
					ss := p.table[l]
					if i == 0 { // the root
						if l > 29 && l < 67 { // more than $2^{31}$ possibilities exist
							term = func(k int64) int64 { // scale with $d_0=1024$, $d_1=1$
								return ((pl.table[k] + 0x3ff) >> 10) * pr.table[l-k]
							}
						}
						ss = 0
						for k := first; k <= pl.table[0] && k < l; k++ {
							ss += term(k)
						}
					}
					r := rng.Unif(ss)
					m := first
					for ss = term(m); ss <= r; ss += term(m) {
						m++
					}
					pl.tag, pr.tag = m, l-m

//line gbecon.gw:495
				}
			}
		}
	} else /*line gbecon.gw:390*/ /*line gbecon.gw:415*/ {
//line gbecon.gw:416
		for i := 2*normN - 2; i >= 0; i-- { // bottom up
			if p := &nodeBlock[i]; p.rchild != nil {
				p.total = p.lchild.total + p.rchild.total
			}
		}
		special := users                                         // the \.{Users} node at the end of |nodeBlock|
		special.link, nodeBlock[0].link = &nodeBlock[0], special // start at the root
		k := int64(1)                                            // |k| is the number of nodes we have tagged or put onto the list
		for k < l {

//line gbecon.gw:434
			p := special.link // remove |p|, the node with greatest |total|
			special.link = p.link
			if p.rchild == nil {
				p.tag = 1 // |p| is a leaf
			} else {
				for _, c := range []*node{p.lchild, p.rchild} {
					q := special
					for q.link.total > c.total {
						q = q.link
					}
					c.link, q.link = q.link, c // insert child |c| in its proper place
				}
				k++
			}

//line gbecon.gw:426
		}
		for p := special.link; p != special; p = p.link {
			p.tag = 1 // tag everything on the list
		}
	} /*line gbecon.gw:390*/

//line gbecon.gw:205

//line gbecon.gw:638
	for i := 2*normN - 1; i >= 0; i-- { // bottom up
		p := &nodeBlock[i]
		if p.SIC != 0 { // original leaf
			p.sicList = newGraph.VirginArc()
			p.sicList.Len = p.SIC
		} else {
			pl, pr := p.lchild, p.rchild
			if p.tag == 0 {
				p.tag = pl.tag + pr.tag
			}
			if p.tag <= 1 {

//line gbecon.gw:655
				jj, kk := pl.SIC, pr.SIC
				p.sicList = pl.sicList
				a := p.sicList
				for a.Next != nil {
					a = a.Next
				}
				a.Next = pr.sicList
				for k, q := range nodeIndex {
					if q != nil {
						if q != pl && q != pr {
							q.table[jj] += q.table[kk]
						}
						p.table[k] = pl.table[k] + pr.table[k]
					}
				}
				p.total = pl.total + pr.total
				p.SIC = jj
				p.table[jj] += p.table[kk]
				nodeIndex[jj], nodeIndex[kk] = p, nil

//line gbecon.gw:650
			}
		}
	}

//line gbecon.gw:692
	if omit == 2 {
		nodeIndex[adjSec], nodeIndex[maxN] = nil, nil
	} else if omit == 1 {
		nodeIndex[maxN] = nil
	} else {
		for _, p := range nodeIndex[:maxN] {
			if p != nil {
				p.table[maxN] = p.total - p.table[maxN]
			}
		}
		users.total, users.table[maxN] = users.table[maxN], 0
	}

//line gbecon.gw:626
	for _, p := range nodeIndex {
		if p != nil {
			if threshold == 0 {
				p.thresh = -99999999
			} else {
				p.thresh = (p.total>>16)*threshold + ((p.total&0xffff)*threshold)>>16
			}
		}
	}

//line gbecon.gw:597
	var vertIndex [maxN + 1]*gbgraph.Vertex // the vertex assigned to an SIC code
	i := n
	for k := maxN; k > 0; k-- {
		if p := nodeIndex[k]; p != nil {
			if i == 0 {
				return nil, gbgraph.Impossible // bug in algorithm; this can't happen
			}
			i--
			v := &newGraph.Vertices[i]
			vertIndex[k] = v
			v.Name = p.title
			v.Z.A = p.sicList // |SIC_codes|
			v.Y.I = p.total   // |sector_total|
		}
	}
	if i != 0 {
		return nil, gbgraph.Impossible // and neither can this
	}

//line gbecon.gw:584
	for j := maxN; j > 0; j-- {
		if p := nodeIndex[j]; p != nil {
			for k := maxN; k > 0; k-- {
				if q := nodeIndex[k]; q != nil && p.table[k] != 0 && p.table[k] > q.thresh {
					newGraph.NewArc(vertIndex[j], vertIndex[k], 1)
					vertIndex[j].Arcs.A.I = p.table[k] // |flow|
				}
			}
		}
	}

//line gbecon.gw:206
	if df.Close() != nil {
		return nil, gbgraph.LateDataFault // something's wrong with |"econ.dat"|
	}
	return newGraph, nil
}
