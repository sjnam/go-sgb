//line gbrand/gbrand.gw:27
package gbrand

import (
	"cmp"
	"fmt"
	"strconv"

	"github.com/sjnam/go-sgb/gbflip"  // we will use the {\sc GB\_\,FLIP} routines for random numbers
	"github.com/sjnam/go-sgb/gbgraph" // this package teaches \GO/ about GraphBase
)

//line gbrand/gbrand.gw:164
const maxSpan = 1 << 31 // |maxLen-minLen| must be less than this

//line gbrand/gbrand.gw:289
type (
	magicTable struct {
		kk    int64        // $31-\lceil\mskip1mu\lg n\rceil$
		entry []magicEntry // there are |nn| of these, where $|nn|=2^{\lceil\mskip1mu\lg n\rceil}$
	}
	magicEntry struct {
		prob int64 // a probability, multiplied by $2^{31}$ and translated
		inx  int64 // index that might be selected
	}

//line gbrand/gbrand.gw:298
)

//line gbrand/gbrand.gw:360
type node struct {
	key int64 // a numeric quantity
	j   int64 // a vertex number to be selected with probability $|key|/2^{30}$
}

//line gbrand/gbrand.gw:131
func RandomGraph(n int64, // number of vertices desired
	m int64, // number of arcs or edges desired
	multi int64, // allow duplicate arcs?
	self bool, // allow self loops?
	directed bool, // directed graph?
	distFrom []int64, // distribution of arc sources
	distTo []int64, // distribution of arc destinations
	minLen, maxLen int64, // bounds on random lengths
	seed int64) (*gbgraph.Graph, error) { // random number seed
	if n <= 0 {
		return nil, gbgraph.BadSpecs // we gotta have a vertex
	}
	if minLen > maxLen {
		return nil, gbgraph.VeryBadSpecs // what are you trying to do?
	}
	if uint64(maxLen-minLen) >= maxSpan {
		return nil, gbgraph.BadSpecs + 1 // too much range
	}

//line gbrand/gbrand.gw:251
	if err := checkDist(distFrom, n, gbgraph.InvalidOperand); err != nil {
		return nil, err
	}
	if err := checkDist(distTo, n, gbgraph.InvalidOperand+5); err != nil {
		return nil, err
	}

//line gbrand/gbrand.gw:150
	rng := gbflip.New(seed)

//line gbrand/gbrand.gw:167
	newGraph := gbgraph.NewGraph(n) // the graph constructed by |RandomGraph|
	for k := range n {
		newGraph.Vertices[k].Name = strconv.FormatInt(k, 10)
	}
	newGraph.ID = fmt.Sprintf("random_graph(%d,%d,%d,%d,%d,%s,%s,%d,%d,%d)",
		n, m, cmp.Compare(multi, 0), bit(self), bit(directed),
		distCode(distFrom), distCode(distTo), minLen, maxLen, seed)

//line gbrand/gbrand.gw:152

//line gbrand/gbrand.gw:301
	var fromTable, toTable *magicTable // alias tables
	if distFrom != nil {
		fromTable = walker(n, distFrom)
	}
	if distTo != nil {
		toTable = walker(n, distTo)
	}
	randomVertex := func(t *magicTable) *gbgraph.Vertex {
		if t == nil {
			return &newGraph.Vertices[rng.Unif(n)]
		}
		return &newGraph.Vertices[t.pick(rng)]
	}

//line gbrand/gbrand.gw:153
	for mm := m; mm > 0; { // |mm| is the number of arcs or edges we still need to generate

//line gbrand/gbrand.gw:205
		u, v := randomVertex(fromTable), randomVertex(toTable)
		if u == v && !self {
			continue
		}
		var a *gbgraph.Arc
		if multi <= 0 {

//line gbrand/gbrand.gw:225
			for a = u.Arcs; a != nil && a.Tip != v; a = a.Next {
			}

//line gbrand/gbrand.gw:212
		}
		if a != nil {
			if multi == 0 {
				continue // reject a duplicate arc
			}

//line gbrand/gbrand.gw:237
			if len := randLen(rng, minLen, maxLen); len < a.Len {
				a.Len = len
				if !directed {
					a.Partner.Len = len
				}
			}

//line gbrand/gbrand.gw:218
		} else if directed {
			newGraph.NewArc(u, v, randLen(rng, minLen, maxLen))
		} else {
			newGraph.NewEdge(u, v, randLen(rng, minLen, maxLen))
		}

//line gbrand/gbrand.gw:155
		mm--
	}
	return newGraph, nil
}

//line gbrand/gbrand.gw:179
func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func distCode(dist []int64) string {
	if dist != nil {
		return "dist"
	}
	return "0"
}

//line gbrand/gbrand.gw:194
func randLen(rng *gbflip.RNG, minLen, maxLen int64) int64 {
	if minLen == maxLen {
		return minLen // no random number is consumed in this case
	}
	return minLen + rng.Unif(maxLen-minLen+1)
}

//line gbrand/gbrand.gw:262
func checkDist(dist []int64, n int64, code gbgraph.PanicCode) error {
	if dist == nil {
		return nil
	}
	var acc int64 // sum of probabilities
	for _, p := range dist[:min(n, int64(len(dist)))] {
		if p < 0 {
			return code // |dist| contains a negative entry
		}
		if p > 0x40000000-acc {
			return code + 1 // probability too high
		}
		acc += p
	}
	if acc != 0x40000000 {
		return code + 2 // |dist| table doesn't sum to $2^{30}$
	}
	return nil
}

//line gbrand/gbrand.gw:320
func (t *magicTable) pick(rng *gbflip.RNG) int64 {
	uu := rng.Next() // uniform random number
	k := uu >> t.kk
	if magic := &t.entry[k]; uu > magic.prob {
		return magic.inx
	}
	return k
}

//line gbrand/gbrand.gw:366
func walker(n int64, // conceptual length of |dist| vector
	dist []int64) *magicTable { // distribution table, which sums to $2^{30}$
	nn := int64(1)  // this will be increased to $2^{\lceil\mskip1mu\lg n\rceil}$
	kk := int64(31) // this will be decreased to $31-\lceil\mskip1mu\lg n\rceil$
	for ; nn < n; nn += nn {
		kk--
	}
	table := make([]magicEntry, nn) // this will be the magic table we compute

//line gbrand/gbrand.gw:385
	var hi, lo []node    // nodes not yet included in magic table
	t := 0x40000000 / nn // average |key| value; this division is exact
	for j := nn - 1; j >= 0; j-- {
		p := node{j: j}
		if j < n && j < int64(len(dist)) {
			p.key = dist[j]
		}
		if p.key > t {
			hi = append(hi, p)
		} else {
			lo = append(lo, p)
		}
	}

//line gbrand/gbrand.gw:375
	for len(hi) > 0 {

//line gbrand/gbrand.gw:408
		p, q := hi[len(hi)-1], lo[len(lo)-1]
		hi, lo = hi[:len(hi)-1], lo[:len(lo)-1]
		x := t*q.j + q.key - 1
		table[q.j] = magicEntry{x + x + 1, p.j}
		// we have just given |q.key| units of probability to vertex |q.j|,
		// and |t-q.key| units to vertex |p.j|
		p.key -= t - q.key
		if p.key > t {
			hi = append(hi, p)
		} else {
			lo = append(lo, p)
		}

//line gbrand/gbrand.gw:377
	}
	for len(lo) > 0 {

//line gbrand/gbrand.gw:425
		q := lo[len(lo)-1]
		lo = lo[:len(lo)-1]
		x := t*q.j + t - 1
		table[q.j].prob = x + x + 1 // that's |t| units of probability for vertex |q.j|

//line gbrand/gbrand.gw:380
	}
	return &magicTable{kk, table}
}

//line gbrand/gbrand.gw:449
func RandomBigraph(n1, n2 int64, // number of vertices desired in each part
	m int64, // number of edges desired
	multi int64, // allow duplicate edges?
	dist1, dist2 []int64, // distribution of edge endpoints
	minLen, maxLen int64, // bounds on random lengths
	seed int64) (*gbgraph.Graph, error) { // random number seed
	if n1 <= 0 || n2 <= 0 {
		return nil, gbgraph.BadSpecs // illegal options
	}
	n := n1 + n2 // total number of vertices

//line gbrand/gbrand.gw:478
	distFrom, distTo := make([]int64, n), make([]int64, n)
	if dist1 != nil {
		copy(distFrom[:n1], dist1)
	} else {
		for k := range n1 {
			distFrom[k] = (0x40000000 + k) / n1
		}
	}
	if dist2 != nil {
		copy(distTo[n1:], dist2)
	} else {
		for k := range n2 {
			distTo[n1+k] = (0x40000000 + k) / n2
		}
	}

//line gbrand/gbrand.gw:460
	newGraph, err := RandomGraph(n, m, multi, false, false,
		distFrom, distTo, minLen, maxLen, seed)
	if err != nil {
		return nil, err
	}
	newGraph.ID = fmt.Sprintf("random_bigraph(%d,%d,%d,%d,%s,%s,%d,%d,%d)",
		n1, n2, m, cmp.Compare(multi, 0), distCode(dist1), distCode(dist2),
		minLen, maxLen, seed)
	newGraph.MarkBipartite(n1)
	return newGraph, nil
}

//line gbrand/gbrand.gw:515
func RandomLengths(g *gbgraph.Graph, // graph whose lengths will be randomized
	directed bool, // is it directed?
	minLen, maxLen int64, // bounds on random lengths
	dist []int64, // distribution of lengths
	seed int64) error { // random number seed
	if g == nil {
		return gbgraph.MissingOperand // where is |g|?
	}
	if minLen > maxLen {
		return gbgraph.VeryBadSpecs // what are you trying to do?
	}
	if uint64(maxLen-minLen) >= maxSpan {
		return gbgraph.BadSpecs // too much range
	}

//line gbrand/gbrand.gw:542
	var distTable *magicTable // alias table for nonuniform generation
	if dist != nil {
		n := maxLen - minLen + 1
		if err := checkDist(dist, n, gbgraph.InvalidOperand); err != nil {
			return err
		}
		distTable = walker(n, dist)
	}

//line gbrand/gbrand.gw:530
	rng := gbflip.New(seed)
	g.MakeCompoundID("random_lengths(", g, fmt.Sprintf(",%d,%d,%d,%s,%d)",
		bit(directed), minLen, maxLen, distCode(dist), seed))

//line gbrand/gbrand.gw:555
	for u := range g.AllVertices() {
		for a := u.Arcs; a != nil; a = a.Next {
			v := a.Tip
			if !directed && g.Index(u) > g.Index(v) {
				a.Len = a.Partner.Len
				continue
			}
			var len int64 // a random length
			if distTable == nil {
				len = randLen(rng, minLen, maxLen)
			} else {
				len = minLen + distTable.pick(rng)
			}
			a.Len = len
			if !directed && u == v && a.Next == a.Partner {
				a = a.Next
				a.Len = len
			}
		}
	}

//line gbrand/gbrand.gw:534
	return nil
}
