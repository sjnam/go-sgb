//line gbgames.gw:163
package gbgames

import (
	"fmt"
	"path/filepath"

	"github.com/sjnam/go-sgb/gbflip"  // we will use the {\sc GB\_\,FLIP} routines for random numbers
	"github.com/sjnam/go-sgb/gbgraph" // we will use the {\sc GB\_\,GRAPH} data structures
	"github.com/sjnam/go-sgb/gbio"    // we will use the {\sc GB\_\,IO} routines for input
	"github.com/sjnam/go-sgb/gbsort"  // and |LinkSort| for sorting
)

//line gbgames.gw:91
const (
	maxN      = 120
	maxDay    = 128
	maxWeight = 131072

//line gbgames.gw:95
)

//line gbgames.gw:148
const (
	Home    = 1
	Neutral = 2 // this value is halfway between |Home| and |Away|
	Away    = 3

//line gbgames.gw:152
)

//line gbgames.gw:240
type (
	node = gbsort.Node[team]
	// records to be sorted; |Key| is the weight plus $2^{30}$, hence nonnegative
	team struct {
		name           string          // |"College Name"|
		nick           string          // |"Team Nickname"|
		abb            string          // |"ABBR"|
		a0, u0, a1, u1 int64           // team scores in press polls
		conf           string          // conference name, or empty
		vert           *gbgraph.Vertex // vertex corresponding to this team
	}

//line gbgames.gw:251
)

//line gbgames.gw:289
const ma0, mu0, ma1, mu1 = 1451, 666, 1475, 847 // maximum poll values in the data

//line gbgames.gw:179
func Games(n int64, // number of vertices desired
	ap0Weight int64, // coefficient of \\{ap0} in the weight function
	upi0Weight int64, // coefficient of \\{upi0} in the weight function
	ap1Weight int64, // coefficient of \\{ap1} in the weight function
	upi1Weight int64, // coefficient of \\{upi1} in the weight function
	firstDay int64, // lower cutoff for games to be considered
	lastDay int64, // upper cutoff for games to be considered
	seed int64, // random number seed
	dir string) (*gbgraph.Graph, error) {
	return GamesRNG(n, ap0Weight, upi0Weight, ap1Weight, upi1Weight,
		firstDay, lastDay, seed, gbflip.New(seed), dir)
}

//line gbgames.gw:200
func GamesRNG(n, ap0Weight, upi0Weight, ap1Weight, upi1Weight,
	firstDay, lastDay, seed int64, rng *gbflip.RNG, dir string) (*gbgraph.Graph, error) {

//line gbgames.gw:214
	if n <= 0 || n > maxN {
		n = maxN
	}
	for _, w := range []int64{ap0Weight, upi0Weight, ap1Weight, upi1Weight} {
		if w > maxWeight || w < -maxWeight {
			return nil, gbgraph.BadSpecs // the magnitude of at least one weight is too big
		}
	}
	firstDay = max(firstDay, 0)
	if lastDay == 0 || lastDay > maxDay {
		lastDay = maxDay
	}

//line gbgames.gw:203

//line gbgames.gw:228
	newGraph := gbgraph.NewGraph(n) // the graph constructed by |Games|
	newGraph.ID = fmt.Sprintf("games(%d,%d,%d,%d,%d,%d,%d,%d)",
		n, ap0Weight, upi0Weight, ap1Weight, upi1Weight, firstDay, lastDay, seed)
	newGraph.UtilTypes = "IIZSSSIIZZZZZZ"

//line gbgames.gw:204

//line gbgames.gw:292
	nodes := make([]node, maxN)      // array of nodes holding team info
	lookup := make(map[string]*node) // the node having a given abbreviation
	f, err := gbio.Open(filepath.Join(dir, "games.dat"))
	if err != nil {
		return nil, gbgraph.EarlyDataFault // couldn't open |"games.dat"| using
		// GraphBase conventions; |err| tells why
		//
//line gbgames.gw:297
//line gbgames.gw:298
	}
	defer f.RawClose() // this has no effect if we succeed
	for k := range nodes /*line gbgames.gw:303*/ {
//line gbgames.gw:304
		if k > 0 {
			nodes[k].Link = &nodes[k-1]
		}
		p := &nodes[k].Data
		p.abb = f.String(' ')
		if len(p.abb) > 5 || f.Char() != ' ' {
			return nil, gbgraph.SyntaxError // out of sync in \.{games.dat}
		}
		lookup[p.abb] = &nodes[k]
		p.name = f.String('(')
		if len(p.name) > 23 || f.Char() != '(' {
			return nil, gbgraph.SyntaxError + 1 // team name too long
		}
		p.nick = f.String(')')
		if len(p.nick) > 21 || f.Char() != ')' {
			return nil, gbgraph.SyntaxError + 2 // team nickname too long
		}

//line gbgames.gw:331
		p.conf = f.String(';')
		if f.Char() != ';' {
			return nil, gbgraph.SyntaxError + 3 // conference name clobbered
		}
		if p.conf == "Independent" {
			p.conf = ""
		}

//line gbgames.gw:322

//line gbgames.gw:343
		p.a0 = f.Number(10)
		if p.a0 > ma0 || f.Char() != ',' {
			return nil, gbgraph.SyntaxError + 4 // first AP score clobbered
		}
		p.u0 = f.Number(10)
		if p.u0 > mu0 || f.Char() != ';' {
			return nil, gbgraph.SyntaxError + 5 // first UPI score clobbered
		}
		p.a1 = f.Number(10)
		if p.a1 > ma1 || f.Char() != ',' {
			return nil, gbgraph.SyntaxError + 6 // second AP score clobbered
		}
		p.u1 = f.Number(10)
		if p.u1 > mu1 || f.Char() != '\n' {
			return nil, gbgraph.SyntaxError + 7 // second UPI score clobbered
		}
		nodes[k].Key = ap0Weight*p.a0 + upi0Weight*p.u0 +
			ap1Weight*p.a1 + upi1Weight*p.u1 + 0x40000000

//line gbgames.gw:323
		f.NextLine()
	} /*line gbgames.gw:300*/

//line gbgames.gw:205

//line gbgames.gw:371
	sorted := gbsort.LinkSort(&nodes[maxN-1], rng)
	t := int64(0) // this many teams have been chosen
choosing:
	for j := 127; j >= 0; j-- {
		for p := sorted[j]; p != nil; p = p.Link {
			if t == n {
				break choosing // the remaining teams are not being used
			}
			v := &newGraph.Vertices[t] // the next vertex to use

//line gbgames.gw:386
			d := &p.Data
			v.U.I = d.a0<<16 + d.a1 // |ap|
			v.V.I = d.u0<<16 + d.u1 // |upi|
			v.X.S = d.abb           // |abbr|
			v.Y.S = d.nick          // |nickname|
			v.Z.S = d.conf          // |conference|
			v.Name = d.name
			d.vert = v

//line gbgames.gw:381
			t++
		}
	}

//line gbgames.gw:206

//line gbgames.gw:401
	var today int64 // current day of play
	for ; !f.EOF(); f.NextLine() {
		if f.Char() == '>' /*line gbgames.gw:429*/ {
//line gbgames.gw:430
			switch f.Char() { // month code
			case 'A':
				today = -26 // August
			case 'S':
				today = 5 // thirty days hath September
			case 'O':
				today = 35 // October
			case 'N':
				today = 66 // November
			case 'D':
				today = 96 // December
			case 'J':
				today = 127 // January
			default:
				today = 1000
			}
			today += f.Number(10)
			if today < 0 || today > maxDay {
				return nil, gbgraph.SyntaxError - 1 // date was clobbered
			}
			f.NextLine() // now ready to read a non-date line
		} else /*line gbgames.gw:403*/ {
//line gbgames.gw:404
			f.Backup()
		}

//line gbgames.gw:411
		u := teamLookup(f, lookup)
		su := f.Number(10) // points scored by |u|
		var venue int64    // |Home| if |v| is home team, |Neutral| if on neutral ground
		switch f.Char() {
		case '@':
			venue = Home
		case ',':
			venue = Neutral
		default:
			return nil, gbgraph.SyntaxError + 8 // bad syntax in game score line
		}
		v := teamLookup(f, lookup)
		sv := f.Number(10) // points scored by |v|
		if f.Char() != '\n' {
			return nil, gbgraph.SyntaxError + 9 // bad syntax in game score line
		}

//line gbgames.gw:407
		if u != nil && v != nil && today >= firstDay && today <= lastDay /*line gbgames.gw:478*/ {
//line gbgames.gw:479
			newGraph.NewEdge(u, v, su)
			a := u.Arcs // the new arc from |u| to |v|
			a.A.I, a.B.I = venue, today
			a.Partner.Len = sv
			a.Partner.A.I, a.Partner.B.I = Home+Away-venue, today
		} /*line gbgames.gw:407*/
//line gbgames.gw:408
	}

//line gbgames.gw:207
	if f.Close() != nil {
		return nil, gbgraph.LateDataFault // something's wrong with |"games.dat"|
	}
	return newGraph, nil
}

//line gbgames.gw:454
func teamLookup(f *gbio.File, lookup map[string]*node) *gbgraph.Vertex {
	// read and decode an abbreviation
	var abb []byte
	for f.Digit(10) < 0 {
		c := f.Char()
		if c == '\n' {
			return nil // there's no score, so the line will be rejected
		}
		abb = append(abb, c)
	}
	f.Backup() // prepare to re-scan the digit following the abbreviation
	if p := lookup[string(abb)]; p != nil {
		return p.Data.vert
	}
	return nil // not found
}
