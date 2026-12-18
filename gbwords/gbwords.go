//line gbwords.gw:21
package gbwords

import (
	"fmt"
	"math"
	"path/filepath"

	"github.com/sjnam/go-sgb/gbflip"
	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbio"
	"github.com/sjnam/go-sgb/gbsort"
)

//line gbwords.gw:38
type (
	Graph  = gbgraph.Graph
	Vertex = gbgraph.Vertex

//line gbwords.gw:41
)

//line gbwords.gw:124
var maxC = [7]int64{15194, 3560, 4467, 460, 6976, 756, 362} // maximum counts $C_j$

var defaultWtVector = []int64{100, 10, 4, 2, 2, 1, 1, 1, 1} // use this if |wtVector==nil|

//line gbwords.gw:286
const weightBias = 1 << 30

//line gbwords.gw:405
const hashPrime = 6997 // a prime number larger than the total number of words

type wordHash [5][]*Vertex

//line gbwords.gw:172
func Words(n int64, wtVector []int64, wtThreshold, seed int64, dir string) (*Graph, error) {
	rng := gbflip.New(seed)
	usedDefault := wtVector == nil // we'll need to know this when we set the |ID|

//line gbwords.gw:199
	if wtVector == nil {
		wtVector = defaultWtVector
	} else {

//line gbwords.gw:212
		if len(wtVector) < 9 {
			padded := make([]int64, 9)
			copy(padded, wtVector)
			wtVector = padded
		}

//line gbwords.gw:203

//line gbwords.gw:236
		flacc := math.Abs(float64(wtVector[0]))
		if b := math.Abs(float64(wtVector[1])); flacc < b {
			flacc = b
		} // now $|flacc|=\max(\vert a\vert,\vert b\vert)$
		for j := 0; j < 7; j++ {
			flacc += float64(maxC[j]) * math.Abs(float64(wtVector[2+j]))
		}
		if flacc >= float64(0x60000000) { // this constant is $6\times2^{28}=2^{30}+2^{29}$
			return nil, gbgraph.VeryBadSpecs // whoa; the weight vector is way too big
		}

//line gbwords.gw:204

//line gbwords.gw:253
		acc := iabs(wtVector[0])
		if b := iabs(wtVector[1]); acc < b {
			acc = b
		} // now $|acc|=\max(\vert a\vert,\vert b\vert)$
		for j := 0; j < 7; j++ {
			acc += maxC[j] * iabs(wtVector[2+j])
		}
		if acc >= 0x40000000 {
			return nil, gbgraph.BadSpecs // the weight vector is a bit too big
		}

//line gbwords.gw:205
	}

//line gbwords.gw:176

//line gbwords.gw:296
	f, err := gbio.Open(filepath.Join(dir, "words.dat"))
	if err != nil {
		return nil, gbgraph.EarlyDataFault
		// couldn't open |"words.dat"| using GraphBase conventions
		//
//line gbwords.gw:299
//line gbwords.gw:300
	}
	stack, nn, err := readWords(f, wtVector, wtThreshold)
	if cerr := f.Close(); err == nil && cerr != nil {
		err = gbgraph.LateDataFault // something's wrong with |"words.dat"|
	}
	if err != nil {
		return nil, err
	}

//line gbwords.gw:177

//line gbwords.gw:383
	sorted := gbsort.LinkSort(stack, rng)

//line gbwords.gw:425
	if n == 0 || nn < n {
		n = nn
	}
	g := gbgraph.NewGraph(n)
	if usedDefault {
		g.ID = fmt.Sprintf("words(%d,0,%d,%d)", n, wtThreshold, seed)
	} else {
		g.ID = fmt.Sprintf("words(%d,{%d,%d,%d,%d,%d,%d,%d,%d,%d},%d,%d)",
			n, wtVector[0], wtVector[1], wtVector[2], wtVector[3], wtVector[4],
			wtVector[5], wtVector[6], wtVector[7], wtVector[8], wtThreshold, seed)
	}
	g.UtilTypes = "IZZZZZIZZZZZZZ"

//line gbwords.gw:385
	ht := makeWordHash()
	var added int64 // the number of vertices created so far
Outer:
	for j := 127; j >= 0; j-- {
		for p := sorted[j]; p != nil; p = p.Link {

//line gbwords.gw:445
			v := &g.Vertices[added]
			v.Name = p.Data
			v.U.I = p.Key - weightBias
			ht.insert(v, func(k int, r *Vertex) {
				g.NewEdge(v, r, 1)
				v.Arcs.A.I = int64(k)
				v.Arcs.Partner.A.I = int64(k)
			})

//line gbwords.gw:391
			added++
			if added == n {
				break Outer
			}
		}
	}

//line gbwords.gw:178
	return g, nil
}

//line gbwords.gw:265
func iabs(x int64) int64 {
	if x >= 0 {
		return x
	}
	return -x
}

//line gbwords.gw:314
func readWords(f *gbio.File, wtVector []int64, wtThreshold int64) (
	stack *gbsort.Node[string], nn int64, err error,
) {
	for {

//line gbwords.gw:327
		var word [5]byte // the current five-letter word
		for j := range word {
			word[j] = f.Char()
		}
		var wt int64 // the weight of the current word

//line gbwords.gw:347
		switch f.Char() {
		case '*':
			wt = wtVector[0] // `common' word
		case '+':
			wt = wtVector[1] // `advanced' word
		case ' ', '\n':
			wt = 0 // `unusual' word
		default:
			return nil, 0, gbgraph.SyntaxError // unknown type of word
		}
		for j := 0; ; j++ {
			if j == 7 {
				return nil, 0, gbgraph.SyntaxError + 1 // too many counts
			}
			c := f.Number(10) // current count
			if c > maxC[j] {
				return nil, 0, gbgraph.SyntaxError + 2 // count too large
			}
			wt += c * wtVector[2+j]
			if f.Char() != ',' {
				break
			}
		}

//line gbwords.gw:333
		if wt >= wtThreshold { // it qualifies
			stack = &gbsort.Node[string]{Key: wt + weightBias, Data: string(word[:]), Link: stack}
			nn++
		}
		f.NextLine()

//line gbwords.gw:319
		if f.EOF() {
			break
		}
	}
	return stack, nn, nil
}

//line gbwords.gw:410
func makeWordHash() wordHash {
	var ht wordHash
	for i := range ht {
		ht[i] = make([]*Vertex, hashPrime)
	}
	return ht
}

//line gbwords.gw:460
func rawHash(q string) int64 {
	var h int64
	for i := 0; i < 5; i++ {
		h = (h << 5) + int64(q[i])
	}
	return h
}

func blanked(rh int64, q string, k int) int64 {
	return rh - (int64(q[k]) << ((4 - k) * 5))
}

//line gbwords.gw:476
func down(idx int) int {
	if idx == 0 {
		return hashPrime - 1
	}
	return idx - 1
}

//line gbwords.gw:487
func matchExcept(q, r string, k int) bool {
	for i := 0; i < 5; i++ {
		if i != k && q[i] != r[i] {
			return false
		}
	}
	return true
}

//line gbwords.gw:502
func (ht wordHash) insert(v *Vertex, near func(k int, r *Vertex)) {
	q := v.Name
	rh := rawHash(q)
	for k := 0; k < 5; k++ {
		idx := int(blanked(rh, q, k) % hashPrime)
		for ht[k][idx] != nil {
			if near != nil {
				if r := ht[k][idx]; matchExcept(q, r.Name, k) {
					near(k, r)
				}
			}
			idx = down(idx)
		}
		ht[k][idx] = v
	}
}

//line gbwords.gw:538
func FindWord(g *Graph, q string, f func(*Vertex)) *Vertex {
	if len(q) != 5 {
		return nil
	}
	ht := makeWordHash()
	for v := range g.AllVertices() {
		ht.insert(v, nil)
	}

//line gbwords.gw:552
	rh := rawHash(q)
	for idx := int(blanked(rh, q, 0) % hashPrime); ht[0][idx] != nil; idx = down(idx) {
		if r := ht[0][idx]; q[0] == r.Name[0] && matchExcept(q, r.Name, 0) {
			return r
		}
	}

//line gbwords.gw:547

//line gbwords.gw:560
	if f != nil {
		for k := 0; k < 5; k++ {
			for idx := int(blanked(rh, q, k) % hashPrime); ht[k][idx] != nil; idx = down(idx) {
				if r := ht[k][idx]; matchExcept(q, r.Name, k) {
					f(r)
				}
			}
		}
	}

//line gbwords.gw:548
	return nil
}
