//line gbsave.gw:830
package gbsave

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbmiles"
)

const contrived = `* GraphBase graph (util_types IZAZZZZVZZZZSZ,3V,4A)
"somewhat_contrived_example(3.14159265358979323846264338327\
9502884197169399375105820974944592307816406286208998628)",1,
3,"pi"
* Vertices
"look",A0,15,A1
"feel",0,-9,A1
"",0,0,0
* Arcs
V0,A2,3,V1
V1,0,5,0
V1,0,-8,1
0,0,0,0
* Checksum -271828
`

//line gbsave.gw:859
func TestContrivedExample(t *testing.T) {
	g := restore(t, contrived)
	if g.ID != "somewhat_contrived_example(3.14159265358979323846264338327"+
		"9502884197169399375105820974944592307816406286208998628)" {
		t.Errorf("ID = %q", g.ID)
	}
	if g.N != 1 || g.M != 3 || g.YY.S != "pi" || len(g.Vertices) != 3 {
		t.Errorf("N=%d, M=%d, YY=%q, %d vertices", g.N, g.M, g.YY.S, len(g.Vertices))
	}
	arcs := g.ArcRecords()
	if len(arcs) != 4 {
		t.Fatalf("%d arcs, not 4", len(arcs))
	}

//line gbsave.gw:877
	v, a := &g.Vertices[0], arcs[0]
	if v.Name != "look" || v.Arcs != a || v.U.I != 15 || v.W.A != arcs[1] {
		t.Errorf("The first vertex is wrong: %v", v)
	}
	if a.Tip != v || a.Next != arcs[2] || a.Len != 3 || a.B.V != &g.Vertices[1] {
		t.Errorf("The first arc is wrong: %v", a)
	}
	if arcs[1].B.V != nil || arcs[2].B.V != gbgraph.One || arcs[2].B.I != 1 {
		t.Error("The special values 0 and 1 weren't recognized")
	}

//line gbsave.gw:873

//line gbsave.gw:893
	s := save(t, g, nil)
	_, want, _ := strings.Cut(contrived, "* Vertices\n")
	_, got, _ := strings.Cut(s, "* Vertices\n")
	want, _, _ = strings.Cut(want, "* Checksum")
	got, _, _ = strings.Cut(got, "* Checksum")
	if got != want {
		t.Errorf("The vertices and arcs were saved as\n%s", got)
	}
	if save(t, restore(t, s), nil) != s {
		t.Error("The graph changed when it was saved and restored")
	}

//line gbsave.gw:874
}

//line gbsave.gw:909
func restoreString(t *testing.T, s string) (*gbgraph.Graph, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "in.gb")
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return RestoreGraph(path)
}

func restore(t *testing.T, s string) *gbgraph.Graph {
	t.Helper()
	g, err := restoreString(t, s)
	if err != nil {
		t.Fatalf("RestoreGraph: %v", err)
	}
	return g
}

func save(t *testing.T, g *gbgraph.Graph, want error) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out.gb")
	if err := SaveGraph(g, path); err != want {
		t.Fatalf("SaveGraph: %v, not %v", err, want)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

//line gbsave.gw:945
func miles(t *testing.T) *gbgraph.Graph {
	t.Helper()
	g, err := gbmiles.Miles(50, 0, 0, 0, 0, 10, 0, "../data")
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestRoundTrip(t *testing.T) {
	g := miles(t)
	s := save(t, g, nil)
	if first, _, _ := strings.Cut(s, "\n"); g.M <= 306 || g.M > 408 ||
		first != "* GraphBase graph (util_types ZZIIIIZZZZZZZZ,54V,408A)" {
		t.Errorf("The first line for a graph with %d arcs is %q", g.M, first)
	}
	for line := range strings.Lines(s) {
		if len(line) > 80 { // the newline character is included here
			t.Errorf("This line is too long: %q", line)
		}
	}
	g2 := restore(t, s)

//line gbsave.gw:974
	if g2.N != g.N || g2.M != g.M || g2.ID != g.ID || g2.UtilTypes != g.UtilTypes {
		t.Fatalf("The graph %s became %s", g.ID, g2.ID)
	}
	for i := range g.Vertices {
		v, v2 := &g.Vertices[i], &g2.Vertices[i]
		if v2.Name != v.Name || v2.W != v.W || v2.X != v.X || v2.Y != v.Y || v2.Z != v.Z {
			t.Fatalf("Vertex %d, %s, became %s", i, v.Name, v2.Name)
		}
		a, a2 := v.Arcs, v2.Arcs
		for ; a != nil && a2 != nil; a, a2 = a.Next, a2.Next {
			if g2.Index(a2.Tip) != g.Index(a.Tip) || a2.Len != a.Len {
				t.Fatalf("An arc from %s was changed", v.Name)
			}
			if b := a2.Partner; b == nil || b.Partner != a2 || b.Tip != v2 {
				t.Fatalf("An arc from %s has lost its partner", v.Name)
			}
		}
		if a != nil || a2 != nil {
			t.Fatalf("The number of arcs from %s has changed", v.Name)
		}
	}

//line gbsave.gw:968
	if save(t, g2, nil) != s {
		t.Error("The restored graph isn't saved in the same way")
	}
}

//line gbsave.gw:1000
func TestPartners(t *testing.T) {
	g := gbgraph.NewGraph(3)
	u, v, w := &g.Vertices[0], &g.Vertices[1], &g.Vertices[2]
	g.NewArc(u, w, 1)
	g.NewEdge(u, v, 2)
	g.NewEdge(w, w, 3) // a loop
	g.NewArc(v, w, 4)
	g.NewArc(v, w, 5)
	var got string
	for _, a := range restore(t, save(t, g, nil)).ArcRecords() {
		if a.Tip != nil && a.Partner == nil {
			got += "-"
		} else if a.Tip != nil {
			got += string(rune('0' + a.Partner.Len))
		}
	}
	if got != "-2233--" {
		t.Errorf("The partners are %s, not -2233--", got)
	}
}

//line gbsave.gw:1025
func TestChecksum(t *testing.T) {
	s := save(t, miles(t), nil)
	damaged := strings.Replace(s, "Seattle", "Seattla", 1)
	if damaged == s {
		t.Fatal("I can't find Seattle")
	}
	_, sum, _ := strings.Cut(s, "* Checksum ")
	for _, c := range []struct {
		s    string
		want error
	}{
		{"* a comment\n* another (with parentheses)\n" + s, nil},
		{s + "All this is ignored.\n", nil},
		{damaged, gbgraph.LateDataFault},
		{strings.Replace(damaged, sum, "-1\n", 1), nil},
	} {
		if _, err := restoreString(t, c.s); err != c.want {
			t.Errorf("A file that begins with %.20q gave %v, not %v", c.s, err, c.want)
		}
	}
}

//line gbsave.gw:1050
func TestSyntaxErrors(t *testing.T) {
	for _, c := range []struct {
		old, new string
		want     gbgraph.PanicCode
	}{
		{"IZAZ", "IZAG", 0},
		{"3V", "-3V", 0},
		{`"some`, "some", 1},
		{"628)", "628)\n", 2},
		{"* Vertices", "* Vortices", 3},
		{"* Arcs", "* Orcs", 4},
		{"* Checksum", "* Chocsum", 5},
		{"A0,", "A0;", -1},
		{"V0,", "V3,", -2},
		{"V0,", "2,", -3},
		{"A2", "A4", -4},
		{"A2", "1", -5},
		{`"look`, "look", -6},
		{`look"`, "look", -7},
		{"3,V1", "3,V1,", -8},
	} {
		s := strings.Replace(contrived, c.old, c.new, 1)
		if _, err := restoreString(t, s); err != gbgraph.SyntaxError+c.want {
			t.Errorf("%q was changed to %q: %v", c.old, c.new, err)
		}
	}
}

//line gbsave.gw:1082
func TestAnomalies(t *testing.T) {
	g := gbgraph.NewGraph(2)
	u, v := &g.Vertices[0], &g.Vertices[1]
	g.ID = strings.Repeat("0123456789", 16)
	g.NewEdge(u, v, 5)
	u.Name = `say "hi" \ bye`
	v.Name = strings.Repeat("x", 5000)
	g.UtilTypes = "GVAZZZZZZZZZZZ"
	u.U.I = 7                   // the type is illegal
	v.V.V = new(gbgraph.Vertex) // it doesn't belong to |g|
	v.W.A = new(gbgraph.Arc)    // neither does this
	s := save(t, g, badTypeCode|stringTooLong|addrNotInDataArea|badStringChar|ignoredData)

//line gbsave.gw:1105
	_, notes, _ := strings.Cut(s, "\n> ")
	if notes != `WARNING: I had trouble making this file from the given graph!
>> The original util_types had to be corrected.
>> Some data suppressed by Z format was actually nonzero.
>> At least one long string had to be truncated.
>> At least one string character had to be changed to '?'.
>> At least one pointer led out of the data area.
>>  (Pointers to improper data have been changed to 0.)
> You should be able to read this file with restore_graph,
> but the graph you get won't be exactly like the original.
` {
		t.Errorf("These notes are wrong:\n%s", notes)
	}

//line gbsave.gw:1095
	g = restore(t, s)
	u, v = &g.Vertices[0], &g.Vertices[1]
	if g.ID != strings.Repeat("0123456789", 16)[:154] || g.UtilTypes != "ZVAZZZZZZZZZZZ" ||
		u.Name != "say ?hi? ? bye" || v.Name != strings.Repeat("x", 4095) ||
		v.V.V != nil || v.W.A != nil {
		t.Error("The graph wasn't corrected as it should have been")
	}
}

//line gbsave.gw:1123
func TestNoFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nowhere", "foo.gb")
	if err := SaveGraph(nil, path); err != Anomalies(-1) {
		t.Errorf("With no graph, the error is %v", err)
	}
	if err := SaveGraph(gbgraph.NewGraph(1), path); err != Anomalies(-2) {
		t.Errorf("With no directory, the error is %v", err)
	}
	if _, err := RestoreGraph(path); err != gbgraph.EarlyDataFault {
		t.Errorf("With no file, the error is %v", err)
	}
}
