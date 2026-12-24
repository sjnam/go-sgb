//line gblisa.gw:153
package gblisa

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/sjnam/go-sgb/gbgraph" // we will use the {\sc GB\_\,GRAPH} data structures
	"github.com/sjnam/go-sgb/gbio"    // we will use the {\sc GB\_\,IO} routines for input
)

//line gblisa.gw:54
const (
	maxM = 360 // the total number of rows of input data
	maxN = 250 // the total number of columns of input data
	maxD = 255 // maximum pixel value in the input data
)

//line gblisa.gw:116
type Region struct { // rows $[|M0|\,.\,.\,|M1|)$ and columns $[|N0|\,.\,.\,|N1|)$
	M0, M1, N0, N1 int64
}

var (
	Smile = Region{94, 110, 97, 129} // $16\times32$
	Eyes  = Region{61, 80, 91, 140}  // $19\times49$
)

//line gblisa.gw:135
type Matrix struct {
	M, N   int64   // the number of rows and columns
	D      int64   // the maximum pixel value
	M0, M1 int64   // the input came from rows $[|M0|\,.\,.\,|M1|)$
	N0, N1 int64   // and from columns $[|N0|\,.\,.\,|N1|)$
	Pix    []int64 // the |M*N| pixel values, row by row
	ID     string  // for example, |"lisa(360,250,255,0,360,0,250,0,22950000)"|
}

//line gblisa.gw:166
func Lisa(m, n int64, // number of rows and columns desired
	d int64, // maximum pixel value desired
	m0, m1 int64, // input will be from rows $[|m0|\,.\,.\,|m1|)$
	n0, n1 int64, // and from columns $[|n0|\,.\,.\,|n1|)$
	d0, d1 int64, // lower and upper threshold of raw pixel scores
	dir string) (*Matrix, error) {

//line gblisa.gw:183
	if m1 <= 0 || m1 > maxM {
		m1 = maxM
	}
	if m0 < 0 || m1 <= m0 {
		return nil, gbgraph.BadSpecs + 1 // |m0| must be less than |m1|
	}
	if n1 <= 0 || n1 > maxN {
		n1 = maxN
	}
	if n0 < 0 || n1 <= n0 {
		return nil, gbgraph.BadSpecs + 2 // |n0| must be less than |n1|
	}
	capM, capN := m1-m0, n1-n0 // the dimensions of the input
	if m <= 0 {
		m = capM
	}
	if n <= 0 {
		n = capN
	}
	if d <= 0 {
		d = maxD
	}
	if d1 == 0 {
		d1 = maxD * capM * capN
	}
	if d0 < 0 || d1 <= d0 {
		return nil, gbgraph.BadSpecs + 3 // |d0| must be less than |d1|
	}
	if d1 >= 0x80000000 {
		return nil, gbgraph.BadSpecs + 4 // |d1| must be less than $2^{31}$
	}
	capD := d1 - d0 // scale factor
	id := fmt.Sprintf("lisa(%d,%d,%d,%d,%d,%d,%d,%d,%d)", m, n, d, m0, m1, n0, n1, d0, d1)

//line gblisa.gw:173
	matx := make([]int64, m*n) // the matrix constructed by |Lisa|

//line gblisa.gw:337
	df, err := gbio.Open(filepath.Join(dir, "lisa.dat"))
	if err != nil {
		return nil, gbgraph.EarlyDataFault // couldn't open the file
	}
	defer df.RawClose() // this has no effect if we succeed
	for range 5 * m0 {
		df.NextLine() // ignore one fifth of a row of data
	}

//line gblisa.gw:276
	var (
		inRow   [maxN]int64 // a row of input
		kappa   int64       // bottom boundary in giant for the input pixels in |inRow|
		kap     int64       // the first giant row not yet used
		nextKap int64       // bottom boundary in giant for the output pixel in row~|k|
	)
	for k := range m {
		out := matx[k*n : (k+1)*n] // the vector of sums, initially zero
		for nextKap += capM; kap < nextKap; {
			if kap >= kappa {

//line gblisa.gw:355
				for p := 0; ; p += 4 {
					dd := df.Digit(85)
					dd = dd*85 + df.Digit(85)
					dd = dd*85 + df.Digit(85)
					if p == maxN-2 {
						inRow[p], inRow[p+1] = dd>>8, dd&0xff
						break
					}
					dd = dd*85 + df.Digit(85)
					dd = dd*85 + df.Digit(85)
					inRow[p], inRow[p+1] = dd>>24&0xff, dd>>16&0xff
					inRow[p+2], inRow[p+3] = dd>>8&0xff, dd&0xff
					if p%60 == 56 {
						df.NextLine()
					}
				}
				df.NextLine()

//line gblisa.gw:287
				kappa += m
			}
			nk := min(kappa, nextKap) // giant row where something new might happen
			f := nk - kap             // factor by which current input sums should be replicated

//line gblisa.gw:250
			var (
				curPix  = n0  // current position within |inRow|
				lambda  = n   // right boundary in giant for the input pixel in |inRow[curPix]|
				lam     int64 // the first giant column not yet used in the current row
				nextLam int64 // right boundary in giant for the output pixel in column~|l|
			)
			for l := range out {
				sum := int64(0)
				for nextLam += capN; lam < nextLam; {
					if lam >= lambda {
						curPix++
						lambda += n
					}
					nl := min(lambda, nextLam) // giant column where something new might happen
					sum += (nl - lam) * inRow[curPix]
					lam = nl
				}
				out[l] += f * sum
			}

//line gblisa.gw:292
			kap = nk
		}

//line gblisa.gw:317
		for l, sum := range out {
			switch {
			case sum <= d0:
				out[l] = 0
			case sum >= d1:
				out[l] = d
			default:
				out[l] = d * (sum - d0) / capD
			}
		}

//line gblisa.gw:295
	}

//line gblisa.gw:347
	for range 5 * (maxM - m1) {
		df.NextLine() // ignore one fifth of a row of data
	}
	if df.Close() != nil {
		return nil, gbgraph.LateDataFault // checksum or other failure in data file
	}

//line gblisa.gw:175
	return &Matrix{m, n, d, m0, m1, n0, n1, matx, id}, nil
}

//line gblisa.gw:420
func PlaneLisa(m, n int64, // number of rows and columns desired
	d int64, // maximum value desired
	m0, m1 int64, // input will be from rows $[|m0|\,.\,.\,|m1|)$
	n0, n1 int64, // and from columns $[|n0|\,.\,.\,|n1|)$
	d0, d1 int64, // lower and upper threshold of raw pixel scores
	dir string) (*gbgraph.Graph, error) {

//line gblisa.gw:463
	pix, err := Lisa(m, n, d, m0, m1, n0, n1, d0, d1, dir)
	if err != nil {
		return nil, err // |Lisa| has explained the problem
	}
	a := pix.Pix          // the matrix constructed by |Lisa|
	m, n = pix.M, pix.N   // adjust for defaults
	f := make([]int64, n) // |f[j]| is the column of an equivalent element
	regs := int64(0)      // number of vertices generated so far

//line gblisa.gw:482
	for k, apos := m, n*(m+1)-1; k >= 0; k-- {
		for l := n - 1; l >= 0; l, apos = l-1, apos-1 {
			if k < m /*line gblisa.gw:493*/ {
//line gblisa.gw:494
				if k > 0 && a[apos-n] == a[apos] {
					j := l
					for f[j] != j {
						j = f[j] // find the first element
					}
					f[j] = l // link it to the new first element
					a[apos] = l
				} else if f[l] == l {
					a[apos] = -1 - a[apos]
					regs++ // new region found
				} else {
					a[apos] = f[l]
				}
			} /*line gblisa.gw:484*/
//line gblisa.gw:485
			if k > 0 && l < n-1 && a[apos-n] == a[apos-n+1] {
				f[l+1] = l
			}
			f[l] = l
		}
	}

//line gblisa.gw:427

//line gblisa.gw:510
	newGraph := gbgraph.NewGraph(regs) // the graph constructed by |PlaneLisa|
	newGraph.ID = "plane_" + pix.ID
	newGraph.UtilTypes = "ZZZIIIZZIIZZZZ"
	newGraph.UU.I = m // |matrix_rows|
	newGraph.VV.I = n // |matrix_cols|

//line gblisa.gw:428

//line gblisa.gw:527
	regs = 0
	u := make([]*gbgraph.Vertex, n) // table of vertices for previous |n| pixels
	for k, aloc := int64(0), int64(0); k < m; k++ {
		for l := int64(0); l < n; l, aloc = l+1, aloc+1 { // |aloc=k*n+l|
			w := u[l]             // vertex corresponding to position $[k-1,l]$
			var v *gbgraph.Vertex // vertex corresponding to position $[k,l]$
			if a[aloc] < 0 /*line gblisa.gw:548*/ {
//line gblisa.gw:549
				v = &newGraph.Vertices[regs]
				v.Name = strconv.FormatInt(regs, 10)
				v.X.I = -a[aloc] - 1 // |pixel_value|
				v.Y.I = aloc         // |first_pixel|
				regs++
			} else /*line gblisa.gw:533*/ {
//line gblisa.gw:534
				v = u[a[aloc]]
			}
			u[l] = v
			v.Z.I = aloc // |last_pixel|
			if k > 0 && v != w {
				adjac(newGraph, v, w)
			}
			if l > 0 && v != u[l-1] {
				adjac(newGraph, v, u[l-1])
			}
		}
	}

//line gblisa.gw:429
	return newGraph, nil
}

//line gblisa.gw:560
func adjac(g *gbgraph.Graph, u, v *gbgraph.Vertex) {
	for a := range u.AllArcs() {
		if a.Tip == v {
			return
		}
	}
	g.NewEdge(u, v, 1)
}

//line gblisa.gw:591
func BiLisa(m, n int64, // number of rows and columns desired
	m0, m1 int64, // input will be from rows $[|m0|\,.\,.\,|m1|)$
	n0, n1 int64, // and from columns $[|n0|\,.\,.\,|n1|)$
	thresh int64, // threshold defining adjacency
	c bool, // should we prefer dark pixels to light pixels?
	dir string) (*gbgraph.Graph, error) {

//line gblisa.gw:603
	pix, err := Lisa(m, n, 65535, m0, m1, n0, n1, 0, 0, dir)
	if err != nil {
		return nil, err // |Lisa| has explained the problem
	}
	m, n = pix.M, pix.N                 // adjust for defaults
	newGraph := gbgraph.NewGraph(m + n) // the graph constructed by |BiLisa|
	dark := 0
	if c {
		dark = 1
	}
	newGraph.ID = fmt.Sprintf("bi_lisa(%d,%d,%d,%d,%d,%d,%d,%d)",
		m, n, pix.M0, pix.M1, pix.N0, pix.N1, thresh, dark)
	newGraph.SetUtilType(7, 'I') // enable field |B.I|
	newGraph.MarkBipartite(m)
	for k := range m { // row vertices are called |"r0"|, |"r1"|, etc.
		newGraph.Vertices[k].Name = fmt.Sprintf("r%d", k)
	}
	for l := range n { // column vertices are called |"c0"|, |"c1"|, etc.
		newGraph.Vertices[m+l].Name = fmt.Sprintf("c%d", l)
	}

//line gblisa.gw:598

//line gblisa.gw:628
	for k := range m {
		u := &newGraph.Vertices[k]
		for l := range n {
			v := &newGraph.Vertices[m+l]
			if val := pix.Pix[k*n+l]; (val < thresh) == c {
				newGraph.NewEdge(u, v, 1)
				u.Arcs.B.I, v.Arcs.B.I = val, val
			}
		}
	}

//line gblisa.gw:599
	return newGraph, nil
}
