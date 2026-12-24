//line gbroget.gw:68
package gbroget

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sjnam/go-sgb/gbflip"  // we will use the {\sc GB\_\,FLIP} routines for random numbers
	"github.com/sjnam/go-sgb/gbgraph" // and we will use the {\sc GB\_\,GRAPH} data structures
	"github.com/sjnam/go-sgb/gbio"    // we will use the {\sc GB\_\,IO} routines for input
)

//line gbroget.gw:57
const maxN = 1022 // the number of categories in Roget's book

//line gbroget.gw:82
func Roget(n int64, // number of vertices desired
	minDistance int64, // smallest inter-category distance allowed in an arc
	prob int64, // 65536 times the probability of rejecting an arc
	seed int64, // random number seed
	dir string) (*gbgraph.Graph, error) {
	rng := gbflip.New(seed)
	if n <= 0 || n > maxN {
		n = maxN
	}

//line gbroget.gw:100
	newGraph := gbgraph.NewGraph(n) // the graph constructed by |Roget|
	newGraph.ID = fmt.Sprintf("roget(%d,%d,%d,%d)", n, minDistance, prob, seed)
	newGraph.UtilTypes = "IZZZZZZZZZZZZZ"

//line gbroget.gw:92

//line gbroget.gw:117
	var mapping [maxN + 1]*gbgraph.Vertex // the vertex corresponding to a given category
	var cats [maxN]int64                  // table of category numbers that have not yet been used
	for k := range cats {
		cats[k] = int64(k) + 1
	}
	for t, k := n-1, int64(maxN); t >= 0; t-- {
		j := rng.Unif(k)
		mapping[cats[j]] = &newGraph.Vertices[t]
		k--
		cats[j] = cats[k]
	}

//line gbroget.gw:93

//line gbroget.gw:142
	f, err := gbio.Open(filepath.Join(dir, "roget.dat"))
	if err != nil {
		return nil, gbgraph.EarlyDataFault
		// couldn't open |"roget.dat"| using GraphBase conventions
		//
//line gbroget.gw:145
//line gbroget.gw:146
	}
	defer f.RawClose() // this has no effect if we succeed
	k := int64(1)
	for ; !f.EOF(); k++ /*line gbroget.gw:165*/ {
//line gbroget.gw:166
		if v := mapping[k]; v != nil { // yes, this category has been selected
			if f.Number(10) != k {
				return nil, gbgraph.SyntaxError // out of synch
			}
			v.Name = f.String(':')
			if f.Char() != ':' {
				return nil, gbgraph.SyntaxError + 1 // no colon found
			}
			v.U.I = k

//line gbroget.gw:182
		arcs:
			for j := f.Number(10); j != 0; j = f.Number(10) {
				if j > maxN {
					return nil, gbgraph.SyntaxError + 2 // category code out of range
				}
				if u := mapping[j]; u != nil && max(j-k, k-j) >= minDistance &&
					(prob == 0 || rng.Next()>>15 >= prob) {
					newGraph.NewArc(v, u, 1)
				}
				switch f.Char() {
				case ' ': // another number follows
				case '\\':
					f.NextLine()
					if f.Char() != ' ' {
						return nil, gbgraph.SyntaxError + 3
						// space should begin a continuation line
					}
				case '\n':
					break arcs
				default:
					return nil, gbgraph.SyntaxError + 4
					// illegal character following category number
				}
			}
			f.NextLine()

//line gbroget.gw:176
		} else /*line gbroget.gw:217*/ {
//line gbroget.gw:218
			if strings.HasSuffix(f.String('\n'), "\\") {
				f.NextLine() // the first line ended with backslash
			}
			f.NextLine()
		} /*line gbroget.gw:176*/
//line gbroget.gw:177
	} /*line gbroget.gw:149*/
//line gbroget.gw:150
	if f.Close() != nil {
		return nil, gbgraph.LateDataFault // something's wrong with |"roget.dat"|
	}
	if k != maxN+1 {
		return nil, gbgraph.Impossible // we don't have the right value of |maxN|
	}

//line gbroget.gw:94
	return newGraph, nil
}
