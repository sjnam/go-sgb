//line gbbasic.gw:33
package gbbasic

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbbasic.gw:47
type (
	Graph  = gbgraph.Graph
	Vertex = gbgraph.Vertex

//line gbbasic.gw:50
)

//line gbbasic.gw:73
const bufSize = 4096

//line gbbasic.gw:223
const maxD = 91

//line gbbasic.gw:270
const maxNNN = 1000000000

//line gbbasic.gw:1110
const shortImap = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ" +
	"abcdefghijklmnopqrstuvwxyz_^~&@,;.:?!%#$+-*/|<=>()[]{}`'"

//line gbbasic.gw:2126
const (
	Cartesian = iota
	Direct
	Strong

//line gbbasic.gw:2130
)

//line gbbasic.gw:2322
const IndGraph = 1000000000 // when |ind| is a billion or more, we'll look at |Y.G|

//line gbbasic.gw:79
func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

//line gbbasic.gw:184
func Complete(n int64) (*Graph, error) { return Board(n, 0, 0, 0, -1, 0, false) }

//line gbbasic.gw:185
func Transitive(n int64) (*Graph, error) { return Board(n, 0, 0, 0, -1, 0, true) }

//line gbbasic.gw:186
func Empty(n int64) (*Graph, error) { return Board(n, 0, 0, 0, 2, 0, false) }

//line gbbasic.gw:187
func Circuit(n int64) (*Graph, error) { return Board(n, 0, 0, 0, 1, 1, false) }

//line gbbasic.gw:188
func Cycle(n int64) (*Graph, error) { return Board(n, 0, 0, 0, 1, 1, true) }

//line gbbasic.gw:191
func Board(n1, n2, n3, n4 int64, // size of board desired
	piece int64, // type of moves desired
	wrap int64, // mask for coordinate positions that wrap around
	directed bool) (*Graph, error) { // should the graph be directed?
	var nn, wr, del, sig, xx, yy [maxD + 2]int64

//line gbbasic.gw:229
	var d, k int64
	if piece == 0 {
		piece = 1
	}
	if n1 <= 0 {
		n1, n2, n3 = 8, 8, 0
	}
	switch {
	case n2 <= 0:
		k, d, n3, n4 = 2, -n2, 0, 0
	case n3 <= 0:
		k, d, n4 = 3, -n3, 0
	case n4 <= 0:
		k, d = 4, -n4
	default:
		k, d = 5, 4
	}
	nn[1], nn[2], nn[3], nn[4] = n1, n2, n3, n4
	if d == 0 {
		d = k - 1
	}

//line gbbasic.gw:258
	if d > maxD {
		return nil, gbgraph.BadSpecs // too many dimensions
	}
	for j := int64(1); k <= d; j, k = j+1, k+1 {
		nn[k] = nn[j]
	}

//line gbbasic.gw:251
	// now |nn[1]| through |nn[d]| are set up

//line gbbasic.gw:197

//line gbbasic.gw:273
	n := int64(1)
	nnn := 1.0 // approximate size
	for j := int64(1); j <= d; j++ {
		nnn *= float64(nn[j])
		if nnn > maxNNN {
			return nil, gbgraph.VeryBadSpecs // way too big
		}
		n *= nn[j] // this multiplication cannot cause integer overflow
	}
	newGraph := gbgraph.NewGraph(n)
	newGraph.ID = fmt.Sprintf("board(%d,%d,%d,%d,%d,%d,%d)",
		n1, n2, n3, n4, piece, wrap, bit(directed))
	newGraph.UtilTypes = "ZZZIIIZZZZZZZZ"

//line gbbasic.gw:302
	for i := range n {
		v := &newGraph.Vertices[i]
		v.Name = join(xx[1:d+1], '.')
		v.X.I, v.Y.I, v.Z.I = xx[1], xx[2], xx[3]

//line gbbasic.gw:313
		k := d
		for ; k > 0 && xx[k]+1 == nn[k]; k-- {
			xx[k] = 0
		}
		if k > 0 {
			xx[k]++ // increase coordinate |k|
		}

//line gbbasic.gw:307
	}

//line gbbasic.gw:198

//line gbbasic.gw:365
	for k, w := int64(1), wrap; k <= d; k, w = k+1, w>>1 {
		wr[k] = w & 1
	} // |sig| and |del| are already zero

//line gbbasic.gw:348
	p := max(piece, -piece)
	for {

//line gbbasic.gw:376
		k := d
		for ; sig[k]+(del[k]+1)*(del[k]+1) > p; k-- {
			del[k] = 0
		}
		if k == 0 {
			break
		}
		del[k]++
		sig[k+1] = sig[k] + del[k]*del[k]
		for k++; k <= d; k++ {
			sig[k+1] = sig[k]
		}
		if sig[d+1] < p {
			continue
		}

//line gbbasic.gw:351
		for {

//line gbbasic.gw:407
			for i := range n {
				v := &newGraph.Vertices[i]

//line gbbasic.gw:424
				yy = xx
			moves:
				for l := int64(1); ; l++ {
					for k := int64(1); k <= d; k++ {
						yy[k] += del[k]
					}

//line gbbasic.gw:441
					for k := int64(1); k <= d; k++ {
						if yy[k] >= 0 && yy[k] < nn[k] {
							continue
						}
						if wr[k] == 0 {
							break moves
						}
						for yy[k] < 0 {
							yy[k] += nn[k]
						}
						for yy[k] >= nn[k] {
							yy[k] -= nn[k]
						}
					}

//line gbbasic.gw:431
					if piece < 0 && yy == xx {
						break
					}

//line gbbasic.gw:457
					j := yy[1]
					for k := int64(2); k <= d; k++ {
						j = nn[k]*j + yy[k]
					}
					if directed {
						newGraph.NewArc(v, &newGraph.Vertices[j], l)
					} else {
						newGraph.NewEdge(v, &newGraph.Vertices[j], l)
					}

//line gbbasic.gw:435
					if piece > 0 {
						break
					}
				}

//line gbbasic.gw:410

//line gbbasic.gw:313
				k := d
				for ; k > 0 && xx[k]+1 == nn[k]; k-- {
					xx[k] = 0
				}
				if k > 0 {
					xx[k]++ // increase coordinate |k|
				}

//line gbbasic.gw:411
			}

//line gbbasic.gw:353

//line gbbasic.gw:395
			k := d
			for ; del[k] <= 0; k-- {
				del[k] = -del[k]
			}
			if sig[k] == 0 {
				break // all but |del[k]| were negative or zero
			}
			del[k] = -del[k] // some entry preceding |del[k]| is positive

//line gbbasic.gw:354
		}
	}

//line gbbasic.gw:199
	return newGraph, nil
}

//line gbbasic.gw:325
func join(x []int64, sep byte) string {
	var sb strings.Builder
	for i, v := range x {
		if i > 0 {
			sb.WriteByte(sep)
		}
		sb.WriteString(strconv.FormatInt(v, 10))
	}
	return sb.String()
}

//line gbbasic.gw:538
func Simplex(n int64, // the constant sum of all coordinates
	n0, n1, n2, n3, n4 int64, // constraints on coordinates
	directed bool) (*Graph, error) { // should the graph be directed?
	var nn, sig, xx, yy [maxD + 2]int64

//line gbbasic.gw:549
	var d, k int64
	if n0 == 0 {
		n0 = -2
	}
	if n0 < 0 {
		k, d, n1, n2, n3, n4 = 2, -n0, 0, 0, 0, 0
		nn[0] = n
	} else {

//line gbbasic.gw:569
		switch {
		case n1 <= 0:
			k, d, n2, n3, n4 = 2, -n1, 0, 0, 0
		case n2 <= 0:
			k, d, n3, n4 = 3, -n2, 0, 0
		case n3 <= 0:
			k, d, n4 = 4, -n3, 0
		case n4 <= 0:
			k, d = 5, -n4
		default:
			k, d = 6, 4
		}
		n0, n1, n2, n3, n4 = min(n0, n), min(n1, n), min(n2, n), min(n3, n), min(n4, n)
		nn[0], nn[1], nn[2], nn[3], nn[4] = n0, n1, n2, n3, n4

//line gbbasic.gw:558
	}
	if d == 0 {
		d = k - 2
	}
	nn[k-1] = nn[0]

//line gbbasic.gw:258
	if d > maxD {
		return nil, gbgraph.BadSpecs // too many dimensions
	}
	for j := int64(1); k <= d; j, k = j+1, k+1 {
		nn[k] = nn[j]
	}

//line gbbasic.gw:564
	// now |nn[0]| through |nn[d]| are set up

//line gbbasic.gw:543

//line gbbasic.gw:595
	if n < 0 || n > maxNNN {
		return nil, gbgraph.NoRoom + 1 // can't allocate |coef| array
	}
	coef := make([]int64, n+1)
	for k := range nn[0] + 1 {
		coef[k] = 1
	} // now |coef| represents the coefficients of $1+z+\cdots+z^{n_0}$
	for j := int64(1); j <= d; j++ {

//line gbbasic.gw:615
		for k, i := n, n-nn[j]-1; i >= 0; k, i = k-1, i-1 {
			coef[k] -= coef[i]
		}
		s := int64(1)
		for k := int64(1); k <= n; k++ {
			s += coef[k]
			if s > maxNNN {
				return nil, gbgraph.VeryBadSpecs // way too big
			}
			coef[k] = s
		}

//line gbbasic.gw:604
	}
	newGraph := gbgraph.NewGraph(coef[n])

//line gbbasic.gw:586
	newGraph.ID = fmt.Sprintf("simplex(%d,%d,%d,%d,%d,%d,%d)",
		n, n0, n1, n2, n3, n4, bit(directed))
	newGraph.UtilTypes = "VVZIIIZZZZZZZZ" // hash table will be used

//line gbbasic.gw:544

//line gbbasic.gw:667
	for k := d; k >= 0; k-- {
		yy[k] = yy[k+1] + nn[k]
	}
	sig[0] = n

//line gbbasic.gw:646
	t := int64(0) // the number of vertices generated so far
	if yy[0] >= n {
		k := int64(0)
		xx[0] = max(0, n-yy[1])
	points:
		for {

//line gbbasic.gw:673
			s := sig[k] - xx[k]
			for k++; k <= d; k++ {
				sig[k] = s
				xx[k] = max(0, s-yy[k+1])
				s -= xx[k]
			}
			if s != 0 {
				return nil, gbgraph.Impossible + 1 // can't happen
			}

//line gbbasic.gw:653
			v := &newGraph.Vertices[t]

//line gbbasic.gw:708
			v.Name = join(xx[:d+1], '.')
			v.X.I, v.Y.I, v.Z.I = xx[0], xx[1], xx[2]

//line gbbasic.gw:655
			newGraph.HashIn(v)
			// enter |v.Name| into the hash table (via utility fields |U,V|)

//line gbbasic.gw:717
			for j := range d {
				if xx[j] == 0 {
					continue
				}
				xx[j]--
				for k := j + 1; k <= d; k++ {
					if xx[k] < nn[k] {
						xx[k]++
						u := newGraph.HashLookup(join(xx[:d+1], '.')) // previous vertex adjacent to |v|
						if u == nil {
							return nil, gbgraph.Impossible + 2 // can't happen
						}

//line gbbasic.gw:737
						if directed {
							newGraph.NewArc(u, v, 1)
						} else {
							newGraph.NewEdge(u, v, 1)
						}

//line gbbasic.gw:730
						xx[k]--
					}
				}
				xx[j]++
			}

//line gbbasic.gw:658
			t++

//line gbbasic.gw:690
			for k = d - 1; ; k-- {
				if k < 0 {
					break points
				}
				if xx[k] < sig[k] && xx[k] < nn[k] {
					break
				}
			}
			xx[k]++

//line gbbasic.gw:660
		}
	}
	if t != newGraph.N {
		return nil, gbgraph.Impossible // can't happen
	}

//line gbbasic.gw:545
	return newGraph, nil
}

//line gbbasic.gw:791
func DisjointSubsets(n, k int64) (*Graph, error) {
	return Subsets(k, 1, 1-n, 0, 0, 0, 1, false)
}

func Petersen() (*Graph, error) {
	return DisjointSubsets(5, 2)
}

//line gbbasic.gw:800
func Subsets(n int64, // the number of elements in the multiset
	n0, n1, n2, n3, n4 int64, // multiplicities of elements
	sizeBits uint64, // intersection sizes that trigger arcs
	directed bool) (*Graph, error) { // should the graph be directed?
	var nn, sig, xx, yy [maxD + 2]int64

//line gbbasic.gw:549
	var d, k int64
	if n0 == 0 {
		n0 = -2
	}
	if n0 < 0 {
		k, d, n1, n2, n3, n4 = 2, -n0, 0, 0, 0, 0
		nn[0] = n
	} else {

//line gbbasic.gw:569
		switch {
		case n1 <= 0:
			k, d, n2, n3, n4 = 2, -n1, 0, 0, 0
		case n2 <= 0:
			k, d, n3, n4 = 3, -n2, 0, 0
		case n3 <= 0:
			k, d, n4 = 4, -n3, 0
		case n4 <= 0:
			k, d = 5, -n4
		default:
			k, d = 6, 4
		}
		n0, n1, n2, n3, n4 = min(n0, n), min(n1, n), min(n2, n), min(n3, n), min(n4, n)
		nn[0], nn[1], nn[2], nn[3], nn[4] = n0, n1, n2, n3, n4

//line gbbasic.gw:558
	}
	if d == 0 {
		d = k - 2
	}
	nn[k-1] = nn[0]

//line gbbasic.gw:258
	if d > maxD {
		return nil, gbgraph.BadSpecs // too many dimensions
	}
	for j := int64(1); k <= d; j, k = j+1, k+1 {
		nn[k] = nn[j]
	}

//line gbbasic.gw:564
	// now |nn[0]| through |nn[d]| are set up

//line gbbasic.gw:806

//line gbbasic.gw:595
	if n < 0 || n > maxNNN {
		return nil, gbgraph.NoRoom + 1 // can't allocate |coef| array
	}
	coef := make([]int64, n+1)
	for k := range nn[0] + 1 {
		coef[k] = 1
	} // now |coef| represents the coefficients of $1+z+\cdots+z^{n_0}$
	for j := int64(1); j <= d; j++ {

//line gbbasic.gw:615
		for k, i := n, n-nn[j]-1; i >= 0; k, i = k-1, i-1 {
			coef[k] -= coef[i]
		}
		s := int64(1)
		for k := int64(1); k <= n; k++ {
			s += coef[k]
			if s > maxNNN {
				return nil, gbgraph.VeryBadSpecs // way too big
			}
			coef[k] = s
		}

//line gbbasic.gw:604
	}
	newGraph := gbgraph.NewGraph(coef[n])

//line gbbasic.gw:813
	newGraph.ID = fmt.Sprintf("subsets(%d,%d,%d,%d,%d,%d,0x%x,%d)",
		n, n0, n1, n2, n3, n4, sizeBits, bit(directed))
	newGraph.UtilTypes = "ZZZIIIZZZZZZZZ" // hash table will not be used

//line gbbasic.gw:807

//line gbbasic.gw:667
	for k := d; k >= 0; k-- {
		yy[k] = yy[k+1] + nn[k]
	}
	sig[0] = n

//line gbbasic.gw:821
	t := int64(0) // the number of vertices generated so far
	if yy[0] >= n {
		k := int64(0)
		xx[0] = max(0, n-yy[1])
	points:
		for {

//line gbbasic.gw:673
			s := sig[k] - xx[k]
			for k++; k <= d; k++ {
				sig[k] = s
				xx[k] = max(0, s-yy[k+1])
				s -= xx[k]
			}
			if s != 0 {
				return nil, gbgraph.Impossible + 1 // can't happen
			}

//line gbbasic.gw:828
			v := &newGraph.Vertices[t]

//line gbbasic.gw:708
			v.Name = join(xx[:d+1], '.')
			v.X.I, v.Y.I, v.Z.I = xx[0], xx[1], xx[2]

//line gbbasic.gw:830

//line gbbasic.gw:846
			for i := range t + 1 {
				u := &newGraph.Vertices[i]
				ss := int64(0) // the number of elements common to |u| and |v|
				p := 0         // current position in |u.Name|
				for j := range d + 1 {
					s := int64(0) // coordinate |j| of |u|
					for ; p < len(u.Name) && u.Name[p] != '.'; p++ {
						s = 10*s + int64(u.Name[p]-'0')
					}
					p++
					ss += min(xx[j], s)
				}
				if sizeBits>>ss&1 != 0 {

//line gbbasic.gw:737
					if directed {
						newGraph.NewArc(u, v, 1)
					} else {
						newGraph.NewEdge(u, v, 1)
					}

//line gbbasic.gw:860
				}
			}

//line gbbasic.gw:831
			t++

//line gbbasic.gw:690
			for k = d - 1; ; k-- {
				if k < 0 {
					break points
				}
				if xx[k] < sig[k] && xx[k] < nn[k] {
					break
				}
			}
			xx[k]++

//line gbbasic.gw:833
		}
	}
	if t != newGraph.N {
		return nil, gbgraph.Impossible // can't happen
	}

//line gbbasic.gw:808
	return newGraph, nil
}

//line gbbasic.gw:918
func AllPerms(n int64, directed bool) (*Graph, error) {
	return Perms(1-n, 0, 0, 0, 0, 0, directed)
}

//line gbbasic.gw:947
func Perms(n0, n1, n2, n3, n4 int64, // composition of the multiset
	maxInv int64, // maximum number of inversions
	directed bool) (*Graph, error) { // should the graph be directed?
	var nn [maxD + 2]int64

//line gbbasic.gw:958
	if n0 == 0 {
		n0, n1 = 1, 0 // convert the empty set into $\{0\}$
	} else if n0 < 0 {
		n0, n1 = 1, n0
	}
	n := int64(bufSize)
	// this allows us to borrow code from |Simplex|, already written

//line gbbasic.gw:549
	var d, k int64
	if n0 == 0 {
		n0 = -2
	}
	if n0 < 0 {
		k, d, n1, n2, n3, n4 = 2, -n0, 0, 0, 0, 0
		nn[0] = n
	} else {

//line gbbasic.gw:569
		switch {
		case n1 <= 0:
			k, d, n2, n3, n4 = 2, -n1, 0, 0, 0
		case n2 <= 0:
			k, d, n3, n4 = 3, -n2, 0, 0
		case n3 <= 0:
			k, d, n4 = 4, -n3, 0
		case n4 <= 0:
			k, d = 5, -n4
		default:
			k, d = 6, 4
		}
		n0, n1, n2, n3, n4 = min(n0, n), min(n1, n), min(n2, n), min(n3, n), min(n4, n)
		nn[0], nn[1], nn[2], nn[3], nn[4] = n0, n1, n2, n3, n4

//line gbbasic.gw:558
	}
	if d == 0 {
		d = k - 2
	}
	nn[k-1] = nn[0]

//line gbbasic.gw:258
	if d > maxD {
		return nil, gbgraph.BadSpecs // too many dimensions
	}
	for j := int64(1); k <= d; j, k = j+1, k+1 {
		nn[k] = nn[j]
	}

//line gbbasic.gw:564
	// now |nn[0]| through |nn[d]| are set up

//line gbbasic.gw:975
	var s, ss int64 // |ss| is the max inversions known to be possible
	for _, m := range nn[:d+1] {
		if m >= bufSize {
			return nil, gbgraph.BadSpecs // too many elements in the multiset
		}
		ss += s * m
		s += m
	}
	if s >= bufSize {
		return nil, gbgraph.BadSpecs + 1 // too many elements in the multiset
	}
	n = s
	if maxInv <= 0 || maxInv > ss {
		maxInv = ss
	}

//line gbbasic.gw:952

//line gbbasic.gw:1000
	coef := make([]int64, maxInv+1)
	coef[0] = 1
	s = nn[0]
	for j := int64(1); j <= d; j++ {

//line gbbasic.gw:1024
		for k := int64(1); k <= nn[j]; k++ {
			for i, ii := maxInv, maxInv-k-s; ii >= 0; i, ii = i-1, ii-1 {
				coef[i] -= coef[ii]
			}
			for i, ii := k, int64(0); i <= maxInv; i, ii = i+1, ii+1 {
				coef[i] += coef[ii]
				if coef[i] > maxNNN {
					return nil, gbgraph.VeryBadSpecs + 1 // way too big
				}
			}
		}

//line gbbasic.gw:1005
		s += nn[j]
	}
	nverts := int64(1) // the number of vertices
	for _, c := range coef[1:] {
		nverts += c
		if nverts > maxNNN {
			return nil, gbgraph.VeryBadSpecs // way too big
		}
	}
	newGraph := gbgraph.NewGraph(nverts)
	newGraph.ID = fmt.Sprintf("perms(%d,%d,%d,%d,%d,%d,%d)",
		n0, n1, n2, n3, n4, maxInv, bit(directed))
	newGraph.UtilTypes = "VVZZZZZZZZZZZZ" // hash table will be used

//line gbbasic.gw:953

//line gbbasic.gw:1065
	xtab := make([]int64, n+1)
	ytab := make([]int64, n+1) // initially zero
	ztab := make([]int64, 1, n+1)
	for j, m := range nn[:d+1] {
		for range m {
			ztab = append(ztab, int64(j))
		}
	}
	copy(xtab, ztab)

//line gbbasic.gw:1051
	m := int64(0) // current number of inversions
	t := int64(0) // the number of vertices generated so far
	for {
		v := &newGraph.Vertices[t]

//line gbbasic.gw:1114
		buffer := make([]byte, n)
		for i, x := range xtab[1:] {
			buffer[i] = shortImap[x]
		}
		v.Name = string(buffer)
		newGraph.HashIn(v) // enter |v.Name| into the hash table (via utility fields |U,V|)

//line gbbasic.gw:1056

//line gbbasic.gw:1127
		for j := int64(1); j < n; j++ {
			if xtab[j] > xtab[j+1] {
				buffer[j-1], buffer[j] = buffer[j], buffer[j-1]
				u := newGraph.HashLookup(string(buffer)) // previous vertex adjacent to |v|
				if u == nil {
					return nil, gbgraph.Impossible + 2 // can't happen
				}

//line gbbasic.gw:737
				if directed {
					newGraph.NewArc(u, v, 1)
				} else {
					newGraph.NewEdge(u, v, 1)
				}

//line gbbasic.gw:1135
				buffer[j-1], buffer[j] = buffer[j], buffer[j-1]
			}
		}

//line gbbasic.gw:1057
		t++

//line gbbasic.gw:1081
		k := n
		for ; k > 0; k-- {
			if m < maxInv && ytab[k] < k-1 && (ytab[k] < ytab[k-1] || ztab[k] > ztab[k-1]) {
				break
			}
			if ytab[k] != 0 {
				for j := k - ytab[k]; j < k; j++ {
					xtab[j] = xtab[j+1]
				}
				m -= ytab[k]
				ytab[k] = 0
				xtab[k] = ztab[k]
			}
		}
		if k == 0 {
			break
		}
		j := k - ytab[k] // the current location of the $k$th element, $z_k$
		xtab[j], xtab[j-1] = xtab[j-1], ztab[k]
		ytab[k]++
		m++

//line gbbasic.gw:1059
	}
	if t != newGraph.N {
		return nil, gbgraph.Impossible // can't happen
	}

//line gbbasic.gw:954
	return newGraph, nil
}

//line gbbasic.gw:1166
func AllParts(n int64, directed bool) (*Graph, error) {
	return Parts(n, 0, 0, directed)
}

//line gbbasic.gw:1177
func Parts(n int64, // the number being partitioned
	maxParts int64, // maximum number of parts
	maxSize int64, // maximum size of each part
	directed bool) (*Graph, error) { // should the graph be directed?
	var nn, xx, yy, sig [maxD + 2]int64
	if maxParts <= 0 || maxParts > n {
		maxParts = n
	}
	if maxSize <= 0 || maxSize > n {
		maxSize = n
	}
	if n <= 0 || maxParts > maxD {
		return nil, gbgraph.BadSpecs // too many parts allowed
	}

//line gbbasic.gw:1201
	if n > maxNNN {
		return nil, gbgraph.NoRoom + 1 // can't allocate |coef| array
	}
	coef := make([]int64, n+1)
	coef[0] = 1
	for k := int64(1); k <= maxParts; k++ {
		for j, i := n, n-k-maxSize; i >= 0; i, j = i-1, j-1 {
			coef[j] -= coef[i]
		}
		for j, i := k, int64(0); j <= n; i, j = i+1, j+1 {
			coef[j] += coef[i]
			if coef[j] > maxNNN {
				return nil, gbgraph.VeryBadSpecs // way too big
			}
		}
	}
	newGraph := gbgraph.NewGraph(coef[n])
	newGraph.ID = fmt.Sprintf("parts(%d,%d,%d,%d)", n, maxParts, maxSize, bit(directed))
	newGraph.UtilTypes = "VVZZZZZZZZZZZZ" // hash table will be used

//line gbbasic.gw:1192

//line gbbasic.gw:1230
	xx[0], sig[1] = maxSize, n
	for k := int64(1); k <= maxParts; k++ {
		yy[k] = maxParts + 1 - k
	}
	t := int64(0) // the number of vertices generated so far
	if maxSize*maxParts >= n {
		k := int64(1)
		xx[1] = (n-1)/maxParts + 1 // $\lceil n/|maxParts|\rceil$
		for {

//line gbbasic.gw:1254
			s := sig[k] - xx[k]
			for k++; s > 0; k++ {
				sig[k] = s
				xx[k] = (s-1)/yy[k] + 1
				s -= xx[k]
			}
			d := k - 1 // the smallest part is $x_d$

//line gbbasic.gw:1240
			v := &newGraph.Vertices[t]
			v.Name = join(xx[1:d+1], '+')
			newGraph.HashIn(v)
			// enter |v.Name| into the hash table (via utility fields |U,V|)

//line gbbasic.gw:1280
			if d < maxParts {
				xx[d+1] = 0
				for j := int64(1); j <= d; j++ {
					if xx[j] != xx[j+1] {
						for b := xx[j] / 2; b > 0; b-- {
							a := xx[j] - b

//line gbbasic.gw:1301
							k := j + 1
							for ; xx[k] > a; k++ {
								nn[k-1] = xx[k]
							}
							nn[k-1] = a
							for ; xx[k] > b; k++ {
								nn[k] = xx[k]
							}
							nn[k] = b
							for ; k <= d; k++ {
								nn[k+1] = xx[k]
							}

//line gbbasic.gw:1287

//line gbbasic.gw:1315
							u := newGraph.HashLookup(join(nn[1:d+2], '+')) // previous vertex adjacent to |v|
							if u == nil {
								return nil, gbgraph.Impossible + 2 // can't happen
							}

//line gbbasic.gw:1324
							if directed {
								newGraph.NewArc(v, u, 1)
							} else {
								newGraph.NewEdge(v, u, 1)
							}

//line gbbasic.gw:1288
						}
					}
					nn[j] = xx[j]
				}
			}

//line gbbasic.gw:1245
			t++

//line gbbasic.gw:1266
			for k = d - 1; k > 0 && (xx[k] >= sig[k] || xx[k] >= xx[k-1]); k-- {
			}
			if k <= 0 {
				break
			}
			xx[k]++

//line gbbasic.gw:1247
		}
	}
	if t != newGraph.N {
		return nil, gbgraph.Impossible // can't happen
	}

//line gbbasic.gw:1193
	return newGraph, nil
}

//line gbbasic.gw:1372
func AllTrees(n int64, directed bool) (*Graph, error) {
	return Binary(n, 0, directed)
}

//line gbbasic.gw:1380
func Binary(n int64, // the number of internal nodes
	maxHeight int64, // maximum height of a leaf
	directed bool) (*Graph, error) { // should the graph be directed?
	if n < 0 || 2*n+2 > bufSize {
		return nil, gbgraph.BadSpecs // |n| is too huge for us
	}
	if maxHeight <= 0 || maxHeight > n {
		maxHeight = n
	}
	if maxHeight > 30 {
		return nil, gbgraph.VeryBadSpecs // more than a billion vertices
	}

//line gbbasic.gw:1413
	var nverts int64 // the number of vertices
	nn := make([]int64, n+2)
	nn[0], nn[1] = 1, 1
	if n >= 20 && maxHeight >= 6 {

//line gbbasic.gw:1439
		d := int64(1)<<maxHeight - 1 - n
		if d > 8 {
			return nil, gbgraph.BadSpecs + 1 // too many vertices
		}
		if d >= 0 {
			for j := int64(2); j <= maxHeight; j++ {
				for k := d; k > 0; k-- {

//line gbbasic.gw:1456
					ss := 0.0
					for i := range k + 1 {
						ss += float64(nn[i]) * float64(nn[k-i])
					}
					if ss > maxNNN {
						return nil, gbgraph.VeryBadSpecs + 1 // way too big
					}
					s := int64(0)
					for i := range k + 1 {
						s += nn[i] * nn[k-i] // overflow impossible
					}
					nn[k] = s

//line gbbasic.gw:1447
				}
				if i := int64(1)<<j - 1; i <= d {
					nn[i]++ // add $z^{1-2^j}$
				}
			}
			nverts = nn[d]
		}

//line gbbasic.gw:1418
	} else {
		for j := int64(2); j <= maxHeight; j++ {
			for k := n - 1; k > 0; k-- {
				s := int64(0)
				for i := range k + 1 {
					s += nn[i] * nn[k-i] // overflow impossible
				}
				nn[k+1] = s
			}
		}
		nverts = nn[n]
	}
	newGraph := gbgraph.NewGraph(nverts)
	newGraph.ID = fmt.Sprintf("binary(%d,%d,%d)", n, maxHeight, bit(directed))
	newGraph.UtilTypes = "VVZZZZZZZZZZZZ" // hash table will be used

//line gbbasic.gw:1393

//line gbbasic.gw:1528
	d := n + n
	xtab := make([]int64, d+1)
	ytab := make([]int64, d+1)
	ltab := make([]int64, d+1)
	stab := make([]int64, d+1)
	ltab[0] = 1 << maxHeight
	stab[0] = n // |ytab[0]==0|
	buffer := make([]byte, d+1)

//line gbbasic.gw:1510
	t := int64(0) // the number of vertices generated so far
	if ltab[0] > n {
		k := int64(0)
		xtab[0] = min(n, 1)
		for {

//line gbbasic.gw:1538
			for j := k + 1; j <= d; j++ {
				if xtab[j-1] != 0 {
					ltab[j] = ltab[j-1] >> 1
					ytab[j] = ytab[j-1] + ltab[j]
					stab[j] = stab[j-1]
				} else {
					ytab[j] = ytab[j-1] & (ytab[j-1] - 1) // remove least significant 1-bit
					ltab[j] = ytab[j-1] - ytab[j]
					stab[j] = stab[j-1] - 1
				}
				if stab[j] <= ytab[j] {
					xtab[j] = 0
				} else {
					xtab[j] = 1
				} // this is the lexicographically smallest completion
			}

//line gbbasic.gw:1516
			v := &newGraph.Vertices[t]

//line gbbasic.gw:1582
			for i, x := range xtab {
				buffer[i] = "x."[x]
			}

//line gbbasic.gw:1578
			v.Name = string(buffer)
			newGraph.HashIn(v) // enter |v.Name| into the hash table (via utility fields |U,V|)

//line gbbasic.gw:1518

//line gbbasic.gw:1595
			for j := range d {
				if xtab[j] == 1 && xtab[j+1] == 1 {
					i := j + 1
					for s := int64(0); s >= 0; i++ {
						xtab[i] = xtab[i+1]
						s += 2*xtab[i] - 1
					}
					xtab[i] = 1

//line gbbasic.gw:1582
					for i, x := range xtab {
						buffer[i] = "x."[x]
					}

//line gbbasic.gw:1604
					if u := newGraph.HashLookup(string(buffer)); u != nil {

//line gbbasic.gw:1324
						if directed {
							newGraph.NewArc(v, u, 1)
						} else {
							newGraph.NewEdge(v, u, 1)
						}

//line gbbasic.gw:1606
					}
					copy(xtab[j+2:i+1], xtab[j+1:i]) // restore |xtab|
					xtab[j+1] = 1
				}
			}

//line gbbasic.gw:1519
			t++

//line gbbasic.gw:1560
			for k = d - 1; k > 0 && xtab[k] == 0; k-- {
			} // find rightmost 1
			for k--; k >= 0 && (xtab[k] != 0 || ltab[k] <= 1); k-- {
			}
			if k < 0 {
				break
			}
			xtab[k]++

//line gbbasic.gw:1521
		}
	}
	if t != newGraph.N {
		return nil, gbgraph.Impossible // can't happen
	}

//line gbbasic.gw:1394
	return newGraph, nil
}

//line gbbasic.gw:1649
func Complement(g *Graph, // graph to be complemented
	dup bool, // should we double-complement?
	self bool, // should we produce self-loops?
	directed bool) (*Graph, error) { // should the graph be directed?
	if g == nil {
		return nil, gbgraph.MissingOperand // where's |g|?
	}

//line gbbasic.gw:1672
	n := g.N
	newGraph := gbgraph.NewGraph(n)
	for i, v := range g.Vertices[:n] {
		newGraph.Vertices[i].Name = v.Name
	}

//line gbbasic.gw:1657
	newGraph.MakeCompoundID("complement(", g,
		fmt.Sprintf(",%d,%d,%d)", bit(dup), bit(self), bit(directed)))

//line gbbasic.gw:1693
	for i := range n {
		u := &newGraph.Vertices[i] // vertex in |newGraph| corresponding to |g.Vertices[i]|
		for a := range g.Vertices[i].AllArcs() {
			newGraph.Vertices[g.Index(a.Tip)].U.V = u
		}
		for j := range n {
			vv := &newGraph.Vertices[j]
			if (vv.U.V == u) != dup || j == i && !self {
				continue
			}
			if directed {
				newGraph.NewArc(u, vv, 1)
			} else if j >= i {
				newGraph.NewEdge(u, vv, 1)
			}
		}
	}

//line gbbasic.gw:1713
	for i := range newGraph.Vertices[:n] {
		v := &newGraph.Vertices[i]
		v.U.V, v.V.I, v.W.I, v.Z.A = nil, 0, 0, nil
	}

//line gbbasic.gw:1660
	return newGraph, nil
}

//line gbbasic.gw:1751
func Gunion(g, gg *Graph, // graphs to be united
	multi bool, // should we reproduce multiple arcs?
	directed bool) (*Graph, error) { // should the graph be directed?
	if g == nil || gg == nil {
		return nil, gbgraph.MissingOperand // where are |g| and |gg|?
	}

//line gbbasic.gw:1672
	n := g.N
	newGraph := gbgraph.NewGraph(n)
	for i, v := range g.Vertices[:n] {
		newGraph.Vertices[i].Name = v.Name
	}

//line gbbasic.gw:1758
	newGraph.MakeDoubleCompoundID("gunion(", g, ",", gg,
		fmt.Sprintf(",%d,%d)", bit(multi), bit(directed)))

//line gbbasic.gw:1766
	for i := range n {
		vv := &newGraph.Vertices[i] // vertex in |newGraph| corresponding to |g.Vertices[i]|
		for a := g.Vertices[i].Arcs; a != nil; a = a.Next {
			j := g.Index(a.Tip)

//line gbbasic.gw:1796
			u := &newGraph.Vertices[j]
			if directed || i <= j {
				if !multi && u.U.V == vv {
					b, l := u.Z.A, min(u.Z.A.Len, a.Len)

//line gbbasic.gw:1812
					b.Len = l
					if !directed {
						b.Partner.Len = l
					}

//line gbbasic.gw:1801
				} else if directed {
					newGraph.NewArc(vv, u, a.Len)
				} else {
					newGraph.NewEdge(vv, u, a.Len)
				}
				u.U.V = vv // remember that we've seen this
				u.Z.A = vv.Arcs

//line gbbasic.gw:1822
				if i == j && !directed && a.Next != nil && a.Next == a.Partner {
					a = a.Next
				}

//line gbbasic.gw:1809
			}

//line gbbasic.gw:1771
		}
		if i < gg.N {
			for a := gg.Vertices[i].Arcs; a != nil; a = a.Next {
				j := gg.Index(a.Tip)
				if j < n {

//line gbbasic.gw:1796
					u := &newGraph.Vertices[j]
					if directed || i <= j {
						if !multi && u.U.V == vv {
							b, l := u.Z.A, min(u.Z.A.Len, a.Len)

//line gbbasic.gw:1812
							b.Len = l
							if !directed {
								b.Partner.Len = l
							}

//line gbbasic.gw:1801
						} else if directed {
							newGraph.NewArc(vv, u, a.Len)
						} else {
							newGraph.NewEdge(vv, u, a.Len)
						}
						u.U.V = vv // remember that we've seen this
						u.Z.A = vv.Arcs

//line gbbasic.gw:1822
						if i == j && !directed && a.Next != nil && a.Next == a.Partner {
							a = a.Next
						}

//line gbbasic.gw:1809
					}

//line gbbasic.gw:1777
				}
			}
		}
	}

//line gbbasic.gw:1761

//line gbbasic.gw:1713
	for i := range newGraph.Vertices[:n] {
		v := &newGraph.Vertices[i]
		v.U.V, v.V.I, v.W.I, v.Z.A = nil, 0, 0, nil
	}

//line gbbasic.gw:1762
	return newGraph, nil
}

//line gbbasic.gw:1827
func Intersection(g, gg *Graph, // graphs to be intersected
	multi bool, // should we reproduce multiple arcs?
	directed bool) (*Graph, error) { // should the graph be directed?
	if g == nil || gg == nil {
		return nil, gbgraph.MissingOperand // where are |g| and |gg|?
	}

//line gbbasic.gw:1672
	n := g.N
	newGraph := gbgraph.NewGraph(n)
	for i, v := range g.Vertices[:n] {
		newGraph.Vertices[i].Name = v.Name
	}

//line gbbasic.gw:1834
	newGraph.MakeDoubleCompoundID("intersection(", g, ",", gg,
		fmt.Sprintf(",%d,%d)", bit(multi), bit(directed)))

//line gbbasic.gw:1849
	for i := range min(n, gg.N) {
		vv := &newGraph.Vertices[i]
		// vertex in |newGraph| corresponding to vertex |i| in |g| and |gg|

//line gbbasic.gw:1896
		for a := g.Vertices[i].Arcs; a != nil; a = a.Next {
			j := g.Index(a.Tip)
			u := &newGraph.Vertices[j]
			if u.U.V == vv {
				u.V.I++
				u.W.I = min(u.W.I, a.Len)
			} else {
				u.U.V, u.V.I, u.W.I = vv, 0, a.Len
			}

//line gbbasic.gw:1822
			if i == j && !directed && a.Next != nil && a.Next == a.Partner {
				a = a.Next
			}

//line gbbasic.gw:1906
		}

//line gbbasic.gw:1853
		for a := gg.Vertices[i].Arcs; a != nil; a = a.Next {
			j := gg.Index(a.Tip)
			if j >= n || !directed && i > j {
				continue
			}
			u := &newGraph.Vertices[j]
			if u.U.V == vv {
				l := max(u.W.I, a.Len)
				if u.V.I < 0 {

//line gbbasic.gw:1890
					b := u.Z.A // previous arc or edge from |vv| to |u|
					if l < b.Len {

//line gbbasic.gw:1812
						b.Len = l
						if !directed {
							b.Partner.Len = l
						}

//line gbbasic.gw:1893
					}

//line gbbasic.gw:1863
				} else {

//line gbbasic.gw:1871
					if directed {
						newGraph.NewArc(vv, u, l)
					} else {
						newGraph.NewEdge(vv, u, l)
					}

//line gbbasic.gw:1822
					if i == j && !directed && a.Next != nil && a.Next == a.Partner {
						a = a.Next
					}

//line gbbasic.gw:1877
					if !multi {
						u.Z.A = vv.Arcs
						u.V.I = -1
					} else if u.V.I == 0 {
						u.U.V = nil
					} else {
						u.V.I--
					}

//line gbbasic.gw:1865
				}
			}
		}
	}

//line gbbasic.gw:1837

//line gbbasic.gw:1713
	for i := range newGraph.Vertices[:n] {
		v := &newGraph.Vertices[i]
		v.U.V, v.V.I, v.W.I, v.Z.A = nil, 0, 0, nil
	}

//line gbbasic.gw:1838
	return newGraph, nil
}

//line gbbasic.gw:1929
func Lines(g *Graph, // graph whose lines will become vertices
	directed bool) (*Graph, error) { // should the graph be directed?
	if g == nil {
		return nil, gbgraph.MissingOperand // where is |g|?
	}

//line gbbasic.gw:1983
	m := g.M // the number of lines
	if !directed {
		m /= 2
	}
	newGraph := gbgraph.NewGraph(m)
	newGraph.MakeCompoundID("lines(", g, fmt.Sprintf(",%d)", bit(directed)))
	t := int64(0) // the number of lines found so far
	bad := false  // have we detected a violation of the rules?
scan:
	for i := g.N - 1; i >= 0; i-- {
		v := &g.Vertices[i]
		mapped := false // has |v.Z.V| been set?
		for a := v.Arcs; a != nil; a = a.Next {
			vv := a.Tip

//line gbbasic.gw:2010
			j := g.Index(vv)
			if !directed && j < i {
				continue
			}
			if t >= m || !directed && (j >= g.N || a.Partner == nil || a.Partner.Tip != v) {
				bad = true // original graph not undirected
				break scan
			}

//line gbbasic.gw:1998

//line gbbasic.gw:2037
			u := &newGraph.Vertices[t]
			u.U.V, u.V.V, u.W.A = v, vv, a
			if directed {
				u.Name = procrustes(v.Name, (bufSize-3)/2) + "->" + procrustes(vv.Name, bufSize/2-1)
			} else {
				u.Name = procrustes(v.Name, (bufSize-3)/2) + "--" + procrustes(vv.Name, bufSize/2-1)
				if v == vv && a.Next == a.Partner {
					a = a.Next // skip second half of self-loop
				} else {
					a.Partner.Tip = u
				}
			}

//line gbbasic.gw:1999

//line gbbasic.gw:2020
			if !mapped {
				v.Z.V, u.Z.V = u, v.Z.V
				mapped = true
			}

//line gbbasic.gw:2000
			t++
		}
	}
	if bad || t != m {

//line gbbasic.gw:2026
		m = t

//line gbbasic.gw:1964
		var v *Vertex // the vertex of |g| that was most recently restored
		for i := range m {
			u := &newGraph.Vertices[i]
			if u.U.V != v {
				v = u.U.V     // original vertex of |g|
				v.Z.V = u.Z.V // restore original value of |v.Z.V|
				u.Z.V = nil
			}
			if !directed {
				u.W.A.Partner.Tip = v
			}
		}

//line gbbasic.gw:2028
		return nil, gbgraph.InvalidOperand
		// |g| did not obey the conventions for an undirected graph

//line gbbasic.gw:2005
	}

//line gbbasic.gw:1935
	if directed {

//line gbbasic.gw:2056
		for i := range m {
			u := &newGraph.Vertices[i]
			if v := u.V.V; v.Arcs != nil { // |v.Z.V| has been set up
				for j := newGraph.Index(v.Z.V); newGraph.Vertices[j].U.V == v; j++ {
					newGraph.NewArc(u, &newGraph.Vertices[j], 1)
				}
			}
		}

//line gbbasic.gw:1937
	} else {

//line gbbasic.gw:2074
		for i := range m {
			u := &newGraph.Vertices[i]
			v := u.U.V // we look first for prior lines that touch the first vertex
			for j := newGraph.Index(v.Z.V); j < i; j++ {
				newGraph.NewEdge(u, &newGraph.Vertices[j], 1)
			}
			v = u.V.V // then we look for prior lines that touch the other one
			k := g.Index(v)
			mapped := false
			for a := range v.AllArcs() {
				if newGraph.Index(a.Tip) < i {
					newGraph.NewEdge(u, a.Tip, 1)
				} else if j := g.Index(a.Tip); j >= k && j < g.N {
					mapped = true
				}
			}
			if mapped && k > g.Index(u.U.V) {
				for j := newGraph.Index(v.Z.V); newGraph.Vertices[j].U.V == v; j++ {
					newGraph.NewEdge(u, &newGraph.Vertices[j], 1)
				}
			}
		}

//line gbbasic.gw:1939
	}

//line gbbasic.gw:1964
	var v *Vertex // the vertex of |g| that was most recently restored
	for i := range m {
		u := &newGraph.Vertices[i]
		if u.U.V != v {
			v = u.U.V     // original vertex of |g|
			v.Z.V = u.Z.V // restore original value of |v.Z.V|
			u.Z.V = nil
		}
		if !directed {
			u.W.A.Partner.Tip = v
		}
	}

//line gbbasic.gw:1941
	return newGraph, nil
}

//line gbbasic.gw:2051
func procrustes(s string, n int) string {
	return s[:min(len(s), n)]
}

//line gbbasic.gw:2133
func Product(g, gg *Graph, // graphs to be multiplied
	typ int64, // |Cartesian|, |Direct|, or |Strong|
	directed bool) (*Graph, error) { // should the graph be directed?
	if g == nil || gg == nil {
		return nil, gbgraph.MissingOperand // where are |g| and |gg|?
	}

//line gbbasic.gw:2157
	if float64(g.N)*float64(gg.N) > maxNNN {
		return nil, gbgraph.VeryBadSpecs // way too many vertices
	}
	newGraph := gbgraph.NewGraph(g.N * gg.N)
	pair := func(i, j int64) *Vertex { // the vertex $(v_i,v_j')$
		return &newGraph.Vertices[i*gg.N+j]
	}
	for i := range g.N {
		for j := range gg.N {
			pair(i, j).Name = procrustes(g.Vertices[i].Name, bufSize/2-1) + "," +
				procrustes(gg.Vertices[j].Name, (bufSize-1)/2)
		}
	}
	tt := typ & 1
	if typ != 0 {
		tt = 2 - tt
	}
	newGraph.MakeDoubleCompoundID("product(", g, ",", gg,
		fmt.Sprintf(",%d,%d)", tt, bit(directed)))

//line gbbasic.gw:2140
	if typ&1 == 0 {

//line gbbasic.gw:2178
		for i := range gg.N {
			for a := gg.Vertices[i].Arcs; a != nil; a = a.Next {
				j := gg.Index(a.Tip)
				if !directed && i > j {
					continue
				}
				for k := range g.N {
					u, v, l := pair(k, i), pair(k, j), a.Len

//line gbbasic.gw:2194
					if directed {
						newGraph.NewArc(u, v, l)
					} else {
						newGraph.NewEdge(u, v, l)
					}

//line gbbasic.gw:2187
				}

//line gbbasic.gw:1822
				if i == j && !directed && a.Next != nil && a.Next == a.Partner {
					a = a.Next
				}

//line gbbasic.gw:2189
			}
		}

//line gbbasic.gw:2201
		for i := range g.N {
			for a := g.Vertices[i].Arcs; a != nil; a = a.Next {
				j := g.Index(a.Tip)
				if !directed && i > j {
					continue
				}
				for k := range gg.N {
					u, v, l := pair(i, k), pair(j, k), a.Len

//line gbbasic.gw:2194
					if directed {
						newGraph.NewArc(u, v, l)
					} else {
						newGraph.NewEdge(u, v, l)
					}

//line gbbasic.gw:2210
				}

//line gbbasic.gw:1822
				if i == j && !directed && a.Next != nil && a.Next == a.Partner {
					a = a.Next
				}

//line gbbasic.gw:2212
			}
		}

//line gbbasic.gw:2142
	}
	if typ != 0 {

//line gbbasic.gw:2216
		for i := range g.N {
			for a := g.Vertices[i].Arcs; a != nil; a = a.Next {
				j := g.Index(a.Tip)
				if !directed && i > j {
					continue
				}
				for k := range gg.N {
					for aa := range gg.Vertices[k].AllArcs() {
						u, v, l := pair(i, k), pair(j, gg.Index(aa.Tip)), min(a.Len, aa.Len)

//line gbbasic.gw:2194
						if directed {
							newGraph.NewArc(u, v, l)
						} else {
							newGraph.NewEdge(u, v, l)
						}

//line gbbasic.gw:2226
					}
				}

//line gbbasic.gw:1822
				if i == j && !directed && a.Next != nil && a.Next == a.Partner {
					a = a.Next
				}

//line gbbasic.gw:2229
			}
		}

//line gbbasic.gw:2145
	}
	return newGraph, nil
}

//line gbbasic.gw:2282
func BiComplete(n1 int64, // size of first part
	n2 int64, // size of second part
	directed bool) (*Graph, error) { // should all arcs go from first part to second?
	g, err := Board(2, 0, 0, 0, 1, 0, directed) // trivial 2-vertex graph
	if err != nil {
		return nil, err
	}
	g.Vertices[0].Z.I = n1
	g.Vertices[1].Z.I = n2
	newGraph, err := Induced(g, "", false, false, directed)
	if err != nil {
		return nil, err
	}
	newGraph.ID = fmt.Sprintf("bi_complete(%d,%d,%d)", n1, n2, bit(directed))
	newGraph.MarkBipartite(n1)
	return newGraph, nil
}

//line gbbasic.gw:2331
func Wheel(n int64, // size of the rim
	n1 int64, // number of center points
	directed bool) (*Graph, error) { // should all arcs go from center to rim and around?
	g, err := Board(2, 0, 0, 0, 1, 0, directed) // trivial 2-vertex graph
	if err != nil {
		return nil, err
	}
	rim, err := Board(n, 0, 0, 0, 1, 1, directed) // cycle or circuit
	if err != nil {
		return nil, err
	}
	g.Vertices[0].Z.I = n1
	g.Vertices[1].Z.I, g.Vertices[1].Y.G = IndGraph, rim
	newGraph, err := Induced(g, "", false, false, directed)
	if err != nil {
		return nil, err
	}
	newGraph.ID = fmt.Sprintf("wheel(%d,%d,%d)", n, n1, bit(directed))
	return newGraph, nil
}

//line gbbasic.gw:2353
func Induced(g *Graph, // graph marked for induction in its |Z.I| fields
	description string, // string to be mentioned in |newGraph.ID|
	self bool, // should self-loops be permitted?
	multi bool, // should multiple arcs be permitted?
	directed bool) (*Graph, error) { // should the graph be directed?
	if g == nil {
		return nil, gbgraph.MissingOperand // where is |g|?
	}

//line gbbasic.gw:2375
	var n int64  // total number of vertices in induced graph
	var nn int64 // number of negative vertices in induced graph
	for v := range g.AllVertices() {
		if n > IndGraph {
			return nil, gbgraph.VeryBadSpecs // way too big
		}
		if v.Z.I >= IndGraph && v.Y.G == nil {
			return nil, gbgraph.MissingOperand + 1 // substitute graph is missing
		}
		if v.Z.I > 0 {
			n += clones(v)
		} else {
			nn = max(nn, -v.Z.I)
		}
	}
	if n > IndGraph || nn > IndGraph {
		return nil, gbgraph.VeryBadSpecs + 1 // gigantic
	}
	n += nn

//line gbbasic.gw:2369
	newGraph := gbgraph.NewGraph(n)

//line gbbasic.gw:2427
	t := nn // the number of vertices named so far
	for k := range nn {
		newGraph.Vertices[k].Name = strconv.FormatInt(-k-1, 10)
	}
	for v := range g.AllVertices() {
		switch k := v.Z.I; {
		case k == 0:
			v.Z.V = nil
			continue
		case k < 0:
			v.Z.V = &newGraph.Vertices[-k-1]
			continue
		case k <= 2:
			newGraph.Vertices[t].Name = v.Name
			newGraph.Vertices[t+k-1].Name = v.Name + "'"[:k-1]
		case k < IndGraph:
			for j := range k {
				newGraph.Vertices[t+j].Name = fmt.Sprintf("%s:%d", procrustes(v.Name, bufSize-12), j)
			}
		default:

//line gbbasic.gw:2554
			gg := v.Y.G
			for i := range gg.N {
				u := &newGraph.Vertices[t+i]
				u.Name = procrustes(v.Name, bufSize/2-1) + ":" +
					procrustes(gg.Vertices[i].Name, (bufSize-1)/2)
				for a := gg.Vertices[i].Arcs; a != nil; a = a.Next {
					j := gg.Index(a.Tip)
					if i == j && !self || !directed && j < i {
						continue
					}
					uu := &newGraph.Vertices[t+j]

//line gbbasic.gw:2534
					if uu.U.V == u && !multi {
						b := uu.Z.A // existing arc or edge from |u| to |uu|
						if a.Len < b.Len {
							l := a.Len // remember the minimum length

//line gbbasic.gw:1812
							b.Len = l
							if !directed {
								b.Partner.Len = l
							}

//line gbbasic.gw:2539
						}
					} else {
						if directed {
							newGraph.NewArc(u, uu, a.Len)
						} else {
							newGraph.NewEdge(u, uu, a.Len)
						}
						uu.U.V = u
						uu.Z.A = u.Arcs
					}

//line gbbasic.gw:2566

//line gbbasic.gw:1822
					if i == j && !directed && a.Next != nil && a.Next == a.Partner {
						a = a.Next
					}

//line gbbasic.gw:2567
				}
			}

//line gbbasic.gw:2448
		}
		v.Z.V = &newGraph.Vertices[t]
		t += clones(v)
	}

//line gbbasic.gw:2371
	newGraph.MakeCompoundID("induced(", g,
		fmt.Sprintf(",%s,%d,%d,%d)", description, bit(self), bit(multi), bit(directed)))

//line gbbasic.gw:2362

//line gbbasic.gw:2480
	for i := range g.N {
		v := &g.Vertices[i]
		if v.Z.V == nil {
			continue
		}
		first := newGraph.Index(v.Z.V)
		last := first + clones(v) // one more than the last clone of |v|
		for ui := first; ui < last; ui++ {
			u := &newGraph.Vertices[ui]
			if !multi {

//line gbbasic.gw:2524
				for a := range u.AllArcs() {
					a.Tip.U.V, a.Tip.Z.A = u, a
				}

//line gbbasic.gw:2491
			}
			for a := v.Arcs; a != nil; a = a.Next {

//line gbbasic.gw:2499
				vv := a.Tip
				j := g.Index(vv)
				if vv.Z.V == nil || !directed && j < i {
					continue
				}
				k := newGraph.Index(vv.Z.V)
				l := k + clones(vv)
				if i == j && !directed {
					k = ui // skip duplicate edges generated by self-loop
				}
				for ; k < l; k++ {
					uu := &newGraph.Vertices[k]
					if u == uu && !self {
						continue
					}

//line gbbasic.gw:2534
					if uu.U.V == u && !multi {
						b := uu.Z.A // existing arc or edge from |u| to |uu|
						if a.Len < b.Len {
							l := a.Len // remember the minimum length

//line gbbasic.gw:1812
							b.Len = l
							if !directed {
								b.Partner.Len = l
							}

//line gbbasic.gw:2539
						}
					} else {
						if directed {
							newGraph.NewArc(u, uu, a.Len)
						} else {
							newGraph.NewEdge(u, uu, a.Len)
						}
						uu.U.V = u
						uu.Z.A = u.Arcs
					}

//line gbbasic.gw:2515
				}

//line gbbasic.gw:1822
				if i == j && !directed && a.Next != nil && a.Next == a.Partner {
					a = a.Next
				}

//line gbbasic.gw:2494
			}
		}
	}

//line gbbasic.gw:2363

//line gbbasic.gw:2457
	for v := range g.AllVertices() {
		v.Z.V = nil
	}

//line gbbasic.gw:1713
	for i := range newGraph.Vertices[:n] {
		v := &newGraph.Vertices[i]
		v.U.V, v.V.I, v.W.I, v.Z.A = nil, 0, 0, nil
	}

//line gbbasic.gw:2364
	return newGraph, nil
}

//line gbbasic.gw:2399
func clones(v *Vertex) int64 {
	switch k := v.Z.I; {
	case k < 0:
		return 1
	case k >= IndGraph:
		return v.Y.G.N
	default:
		return k
	}
}
