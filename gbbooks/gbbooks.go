//line gbbooks.gw:131
package gbbooks

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sjnam/go-sgb/gbflip"  // we will use the {\sc GB\_\,FLIP} routines for random numbers
	"github.com/sjnam/go-sgb/gbgraph" // we will use the {\sc GB\_\,GRAPH} data structures
	"github.com/sjnam/go-sgb/gbio"    // we will use the {\sc GB\_\,IO} routines for input
	"github.com/sjnam/go-sgb/gbsort"  // and the |LinkSort| routine
)

//line gbbooks.gw:178
const (
	maxChaps = 360 // no book will have this many chapters
	maxChars = 600 // there won't be more characters than this
)

//line gbbooks.gw:235
const maxCode = 1296 // $36\times36$, the number of two-digit codes in radix 36

//line gbbooks.gw:244
type (
	node = gbsort.Node[person]
	// records to be sorted; |Key| is the weight plus $2^{30}$, hence nonnegative
	person struct { // what we know about a character
		code int64           // code number of this character
		in   int64           // number of occurrences in selected chapters
		out  int64           // number of occurrences in unselected chapters
		chap int64           // seen most recently in this chapter
		vert *gbgraph.Vertex // vertex corresponding to this character
	}

//line gbbooks.gw:254
)

//line gbbooks.gw:148
func bgraph(bipartite bool, // should we make the graph bipartite?
	title string, // identification of the selected book
	n int64, // number of vertices desired before exclusion
	x int64, // number of vertices to exclude
	firstChapter, lastChapter int64, // interval of chapters leading to edges
	inWeight int64, // weight coefficient pertaining to chapters in that interval
	outWeight int64, // weight coefficient pertaining to chapters not in that interval
	seed int64, // random number seed
	dir string) (*gbgraph.Graph, error) { // where are the data files?
	rng := gbflip.New(seed)

//line gbbooks.gw:191
	if n <= 0 {
		n = maxChars
	}
	if firstChapter <= 0 {
		firstChapter = 1
	}
	if lastChapter <= 0 {
		lastChapter = maxChaps
	}
	if max(inWeight, -inWeight) > 1000000 || max(outWeight, -outWeight) > 1000000 {
		return nil, gbgraph.BadSpecs // the magnitude of at least one weight is too big
	}
	file := fileName(title, dir)
	f, err := gbio.Open(file)
	if err != nil {
		return nil, gbgraph.EarlyDataFault // couldn't open the file; |err| tells why
	}
	defer f.RawClose() // this has no effect if we succeed

//line gbbooks.gw:159

//line gbbooks.gw:270
	var nodes []*node                                 // the characters, in order of their appearance in the file
	var xnode [maxCode]*node                          // the node, if any, having a given code
	for c := f.Number(36); c != 0; c = f.Number(36) { // note that \.{00} is not a legal code
		if c >= maxCode || f.Char() != ' ' {
			return nil, gbgraph.SyntaxError // unreadable line in data file
		}
		if len(nodes) == maxChars {
			return nil, gbgraph.SyntaxError + 1 // data has too many characters
		}
		p := &node{Data: person{code: c}} // current node entering the system
		if len(nodes) > 0 {
			p.Link = nodes[len(nodes)-1]
		}
		nodes = append(nodes, p)
		xnode[c] = p
		f.NextLine()
	}
	characters := int64(len(nodes)) // the total number of characters in the selected book
	f.NextLine()                    // bypass the blank line that terminates the character data

//line gbbooks.gw:352
	k := int64(1)
	for ; k < maxChaps && !f.EOF(); k++ {
		if strings.HasPrefix(f.String(':'), "&") { // read past the chapter number
			k-- // continuation of previous chapter
		}
		for f.Char() != '\n' {
			c := f.Number(36)
			if c >= maxCode {
				return nil, gbgraph.SyntaxError + 4 // missing punctuation between characters
			}

//line gbbooks.gw:372
			if xnode[c] == nil {
				return nil, gbgraph.SyntaxError + 5 // unknown character
			}
			if p := &xnode[c].Data; p.chap != k {
				p.chap = k
				if k >= firstChapter && k <= lastChapter {
					p.in++
				} else {
					p.out++
				}
			}

//line gbbooks.gw:363
		}
		f.NextLine()
	}
	if k == maxChaps {
		return nil, gbgraph.SyntaxError + 6 // too many chapters
	}
	chapters := k - 1 // the total number of chapters in the selected book

//line gbbooks.gw:263
	if f.Close() != nil {
		return nil, gbgraph.LateDataFault // checksum or other failure in data file
	}

//line gbbooks.gw:160

//line gbbooks.gw:513
	n = min(n, characters)
	if x < 0 || x > n {
		x = n
	}
	lastChapter = min(lastChapter, chapters)
	firstChapter = min(firstChapter, lastChapter+1)
	size := n - x // the number of vertices in |newGraph|
	if bipartite {
		size += lastChapter - firstChapter + 1
	}
	newGraph := gbgraph.NewGraph(size)
	newGraph.UtilTypes = "IZZIISIZZZZZZZ" // declare the types of utility fields
	prefix := ""
	if bipartite {
		prefix = "bi_"
		newGraph.MarkBipartite(n - x)
	}
	chapBase := n - x - firstChapter
	// in the bipartite case, the vertex for chapter~|k| is number |chapBase+k|
	newGraph.ID = fmt.Sprintf("%sbook(\"%s\",%d,%d,%d,%d,%d,%d,%d)",
		prefix, title, n, x, firstChapter, lastChapter, inWeight, outWeight, seed)

//line gbbooks.gw:537
	for _, p := range nodes {
		p.Key = inWeight*p.Data.in + outWeight*p.Data.out + 1<<30
	}
	sorted := gbsort.LinkSort(nodes[characters-1], rng)
	t := int64(0) // we have looked at this many nodes
choosing:
	for j := 127; j >= 0; j-- {
		for p := sorted[j]; p != nil; p = p.Link {
			if t == n {
				break choosing
			}
			if t >= x { // the first |x| nodes are ignored
				p.Data.vert = &newGraph.Vertices[t-x] // choose this node
			}
			t++
		}
	}

//line gbbooks.gw:161

//line gbbooks.gw:558
	f, err = gbio.Open(file)
	if err != nil {
		return nil, gbgraph.Impossible + 1
		// this can't happen, because we were successful before
		//
//line gbbooks.gw:561
//line gbbooks.gw:562
	}
	defer f.RawClose()

//line gbbooks.gw:304
	for c := f.Number(36); c != 0; c = f.Number(36) {
		if v := xnode[c].Data.vert; v != nil {
			if f.Char() != ' ' {
				return nil, gbgraph.Impossible // can't happen
			}
			v.Name = f.String(',') // scan the \<name> part
			if f.Char() != ',' {
				return nil, gbgraph.SyntaxError + 2 // missing comma after \<name>
			}
			if f.Char() != ' ' {
				return nil, gbgraph.SyntaxError + 3 // missing space after comma
			}
			v.Z.S = f.String('\n') // scan the \<description> part
			v.Y.I, v.X.I = xnode[c].Data.in, xnode[c].Data.out
			v.U.I = c
		}
		f.NextLine()
	}
	f.NextLine() // bypass the blank line that terminates the character data

//line gbbooks.gw:565
	if bipartite /*line gbbooks.gw:424*/ {
//line gbbooks.gw:425
		for _, p := range nodes {
			p.Data.chap = 0
		}
		for k := int64(1); !f.EOF(); k++ {
			s := f.String(':') // read the chapter number
			if s[0] == '&' {
				k--
			}
			if k >= firstChapter && k <= lastChapter {
				u := &newGraph.Vertices[chapBase+k]
				if s[0] != '&' {
					u.Name = strings.TrimSuffix(s, "\n")
				}

//line gbbooks.gw:445
				for f.Char() != '\n' {
					p := &xnode[f.Number(36)].Data
					if p.chap != k {
						p.chap = k
						if p.vert != nil {
							newGraph.NewEdge(p.vert, u, 1)
							u.Y.I++
						} else {
							u.X.I++
						}
					}
				}

//line gbbooks.gw:439
			}
			f.NextLine()
		}
	} else /*line gbbooks.gw:565*/ /*line gbbooks.gw:465*/ {
//line gbbooks.gw:466
		var clique []*gbgraph.Vertex // pointers to vertices in the current clique
		for k := int64(1); !f.EOF(); k++ {
			if strings.HasPrefix(f.String(':'), "&") { // read the chapter number
				k--
			}
			if k >= firstChapter && k <= lastChapter {
				for c := f.Char(); c != '\n'; {

//line gbbooks.gw:484
					clique = clique[:0]
					for c = ','; c == ','; c = f.Char() { // repeat until end of the clique
						if v := xnode[f.Number(36)].Data.vert; v != nil { // is that character a selected vertex?
							clique = append(clique, v) // if so, that vertex joins the current clique
						}
					}

//line gbbooks.gw:474
					for i, u := range clique {
						for _, v := range clique[i+1:] /*line gbbooks.gw:492*/ {
//line gbbooks.gw:493
							a := u.Arcs
							for a != nil && a.Tip != v {
								a = a.Next
							}
							if a == nil { // not found, so they weren't already adjacent
								newGraph.NewEdge(u, v, 1)
								a = u.Arcs // the new edge consists of arcs |a| and |a.Partner|
								a.A.I, a.Partner.A.I = k, k
							}
						} /*line gbbooks.gw:475*/
//line gbbooks.gw:476
					}
				}
			}
			f.NextLine()
		}
	} /*line gbbooks.gw:565*/
//line gbbooks.gw:566
	if f.Close() != nil {
		return nil, gbgraph.Impossible + 2
		// again, can hardly happen the second time around
		//
//line gbbooks.gw:568
//line gbbooks.gw:569
	}

//line gbbooks.gw:162
	return newGraph, nil
}

func Book(title string, n, x, firstChapter, lastChapter,
	inWeight, outWeight, seed int64, dir string) (*gbgraph.Graph, error) {
	return bgraph(false, title, n, x, firstChapter, lastChapter,
		inWeight, outWeight, seed, dir)
}

func BiBook(title string, n, x, firstChapter, lastChapter,
	inWeight, outWeight, seed int64, dir string) (*gbgraph.Graph, error) {
	return bgraph(true, title, n, x, firstChapter, lastChapter,
		inWeight, outWeight, seed, dir)
}

//line gbbooks.gw:211
func fileName(title, dir string) string {
	return filepath.Join(dir, title[:min(len(title), 6)]+".dat")
}

//line gbbooks.gw:389
func ChapNames(title, dir string) ([]string, error) {
	f, err := gbio.Open(fileName(title, dir))
	if err != nil {
		return nil, gbgraph.EarlyDataFault // couldn't open the file; |err| tells why
	}
	for f.Number(36) != 0 {
		f.NextLine() // bypass the character data
	}
	f.NextLine() // and the blank line that terminates it
	chapName := []string{""}
	for ; !f.EOF(); f.NextLine() {
		if s := f.String(':'); s[0] != '&' {
			chapName = append(chapName, strings.TrimSuffix(s, "\n"))
		}
	}
	if f.Close() != nil {
		return nil, gbgraph.LateDataFault // checksum or other failure in data file
	}
	return chapName, nil
}
