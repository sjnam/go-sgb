//line gbgames.gw:489
package gbgames

import (
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbgames.gw:501
const dir = "../data"

func must(g *gbgraph.Graph, err error) *gbgraph.Graph {
	if err != nil {
		panic(err)
	}
	return g
}

//line gbgames.gw:513
func TestTeams(t *testing.T) {
	g := must(Games(0, 0, 0, 0, 0, 0, 0, 0, dir))
	if g.N != 120 || g.M != 2*638 || g.ID != "games(120,0,0,0,0,0,128,0)" {
		t.Fatalf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
	}
	conferences, nicknames := make(map[string]int), make(map[string]int)
	var ap, upi int64
	voteless := 0
	for v := range g.AllVertices() {
		conferences[v.Z.S]++
		nicknames[v.Y.S]++
		ap += v.U.I
		upi += v.V.I
		if v.U.I == 0 && v.V.I == 0 {
			voteless++
		}
	}

//line gbgames.gw:534
	if k := conferences[""]; k != 25 {
		t.Errorf("%d teams are independent", k)
	}
	if k := conferences["Ivy"] + conferences["Patriot"]; k != 14 {
		t.Errorf("%d teams belong to division I-AA", k)
	}
	if k := len(conferences) - 1; k != 11 {
		t.Errorf("there are %d conferences", k)
	}
	if len(nicknames) != 94 || nicknames["Tigers"] != 6 || nicknames["Bulldogs"] != 5 {
		t.Errorf("there are %d nicknames, %d Tigers, and %d Bulldogs",
			len(nicknames), nicknames["Tigers"], nicknames["Bulldogs"])
	}
	if ap != 19500<<16+19500 || upi != 5760<<16+7080 {
		t.Errorf("the polls total %d,%d and %d,%d", ap>>16, ap&0xffff, upi>>16, upi&0xffff)
	}
	if voteless != 67 {
		t.Errorf("%d teams received no votes", voteless)
	}

//line gbgames.gw:531
}

//line gbgames.gw:557
func TestArcs(t *testing.T) {
	g := must(Games(0, 0, 0, 0, 0, 0, 0, 0, dir))
	type game struct {
		u, v               string
		su, sv, venue, day int64
	}
	games := make(map[game]bool)
	for v := range g.AllVertices() {
		day := int64(maxDay)
		for a := range v.AllArcs() {
			b := a.Partner
			if b.Tip != v || a.A.I+b.A.I != Home+Away || a.B.I != b.B.I {
				t.Errorf("bad arcs between %s and %s", v.Name, a.Tip.Name)
			}
			if a.B.I > day {
				t.Errorf("%s played on day %d after day %d", v.Name, a.B.I, day)
			}
			day = a.B.I
			games[game{v.X.S, a.Tip.X.S, a.Len, b.Len, a.A.I, day}] = true
		}
	}
	for _, x := range []game{
		{"COLO", "TENN", 31, 31, Neutral, 0},
		{"NAVY", "ARMY", 20, 30, Home, 104},
		{"ARMY", "NAVY", 30, 20, Away, 104},
		{"CMICH", "SJSU", 24, 48, Neutral, 104},
	} {
		if !games[x] {
			t.Errorf("the game %v wasn't played", x)
		}
	}
}

//line gbgames.gw:591
func TestStanford(t *testing.T) {
	g := must(Games(0, 0, 0, 0, 0, 0, 0, 0, dir))
	for v := range g.AllVertices() {
		if v.Name != "Stanford" {
			continue
		}
		inside, outside := 0, make(map[string]string)
		for a := range v.AllArcs() {
			if u := a.Tip; u.Z.S == v.Z.S {
				inside++
			} else {
				outside[u.Name] = u.Z.S
			}
		}
		if v.Z.S != "Pacific Ten" || inside != 8 || len(outside) != 3 ||
			outside["Colorado"] != "Big Eight" || outside["San Jose State"] != "Big West" {
			t.Errorf("Stanford of the %s played %d games inside, and %v", v.Z.S, inside, outside)
		}
		if c, ok := outside["Notre Dame"]; !ok || c != "" {
			t.Error("Stanford didn't play against the independent team of Notre Dame")
		}
	}
}

//line gbgames.gw:620
func TestSelections(t *testing.T) {
	best := must(Games(53, 1, 1, 1, 1, 0, 0, 0, dir))
	rest := must(Games(67, -1, -1, -1, -1, 0, 0, 0, dir))
	for v := range best.AllVertices() {
		if v.U.I == 0 && v.V.I == 0 {
			t.Errorf("nobody voted for %s", v.Name)
		}
	}
	for v := range rest.AllVertices() {
		if v.U.I != 0 || v.V.I != 0 {
			t.Errorf("somebody voted for %s", v.Name)
		}
	}
	half := must(Games(0, 0, 0, 0, 0, 50, 0, 0, dir))
	if half.ID != "games(120,0,0,0,0,50,128,0)" || half.M < 600 || half.M > 700 {
		t.Errorf("%s has %d arcs", half.ID, half.M)
	}

//line gbgames.gw:644
	g, h := must(Games(0, 0, 0, 0, 0, 0, 0, 1, dir)), must(Games(0, 0, 0, 0, 0, 0, 0, 2, dir))
	position := make(map[string]int64)
	for v := range g.AllVertices() {
		position[v.Name] = g.Index(v)
	}
	fixed := 0
	for v := range h.AllVertices() {
		if i, ok := position[v.Name]; !ok {
			t.Errorf("%s is missing", v.Name)
		} else if i == h.Index(v) {
			fixed++
		}
	}
	if fixed > 10 {
		t.Errorf("%d teams appear in the same position", fixed)
	}

//line gbgames.gw:638
	if _, err := Games(0, 0, 0, maxWeight+1, 0, 0, 0, 0, dir); err != gbgraph.BadSpecs {
		t.Error("a weight was too large, but the error was", err)
	}
}
