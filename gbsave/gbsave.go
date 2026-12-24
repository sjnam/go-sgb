//line gbsave.gw:62
package gbsave

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbio"
)

//line gbsave.gw:52
const (
	maxSvString = 4095 // longest strings supported
	maxSvID     = 154  // longest |ID| supported
)

//line gbsave.gw:251
type reader struct {
	f             *gbio.File
	verts         []gbgraph.Vertex // the block of |Vertex| records
	arcs          []gbgraph.Arc    // the block of |Arc| records
	commaExpected bool             // should |fillin| look for a comma?
	err           error            // the first problem encountered, if any
}

//line gbsave.gw:504
type Anomalies int64 // problems accumulated by |SaveGraph|

//line gbsave.gw:521
const (
	badTypeCode       Anomalies = 0x1  // illegal character, is changed to |'Z'|
	stringTooLong     Anomalies = 0x2  // extralong string, is truncated
	addrNotInDataArea Anomalies = 0x4  // address out of range, is changed to |nil|
	badStringChar     Anomalies = 0x10 // illegal string character, is changed to |'?'|
	ignoredData       Anomalies = 0x20 // nonzero value in |'Z'| format, is not output
)

//line gbsave.gw:600
type writer struct {
	g             *gbgraph.Graph         // the graph being saved
	arcNo         map[*gbgraph.Arc]int64 // the number of each arc
	out           *bufio.Writer          // the file being written
	buf           []byte                 // the current line, as far as we know it
	magic         int64                  // the checksum
	commaExpected bool                   // should |trans| supply a comma?
	anomalies     Anomalies              // the problems noticed so far
}

//line gbsave.gw:718
const unexpectedChar = 127

//line gbsave.gw:166
func RestoreGraph(filename string) (*gbgraph.Graph, error) {

//line gbsave.gw:187
	f, err := gbio.RawOpen(filename)
	if err != nil {
		return nil, gbgraph.EarlyDataFault // can't open the file
	}
	defer f.RawClose()
	var utilTypes string
	var n, m int64 // the number of |Vertex| and |Arc| records to allocate
	for {
		s := f.String(')')
		if rest, ok := strings.CutPrefix(s, "* GraphBase graph (util_types "); ok /*line gbsave.gw:207*/ {
//line gbsave.gw:208
			if len(rest) > 14 && strings.Trim(rest[:14], "ZIVSA") == "" {
				utilTypes = rest[:14]
				k, _ := fmt.Sscanf(rest[14:], ",%dV,%dA", &n, &m)
				if k == 2 && n >= 0 && m >= 0 {
					break
				}
			}
		} /*line gbsave.gw:196*/
//line gbsave.gw:197
		if !strings.HasPrefix(s, "*") {
			return nil, gbgraph.SyntaxError // first line is unreadable
		}
		f.NextLine()
	}

//line gbsave.gw:168

//line gbsave.gw:224
	g := &gbgraph.Graph{Vertices: make([]gbgraph.Vertex, n), UtilTypes: utilTypes}
	arcs := make([]gbgraph.Arc, m)
	r := &reader{f: f, verts: g.Vertices, arcs: arcs}
	f.NextLine()
	if f.Char() != '"' {
		return nil, gbgraph.SyntaxError + 1 // missing quotes before graph |ID| string
	}
	id, ok := r.restOfString()
	if !ok {
		return nil, gbgraph.SyntaxError + 2 // missing quotes after graph |ID| string
	}
	g.ID = id

//line gbsave.gw:377
	r.commaExpected = true
	g.N = r.fillin('I').I
	g.M = r.fillin('I').I
	g.UU = r.fillin(utilTypes[8])
	g.VV = r.fillin(utilTypes[9])
	g.WW = r.fillin(utilTypes[10])
	g.XX = r.fillin(utilTypes[11])
	g.YY = r.fillin(utilTypes[12])
	g.ZZ = r.fillin(utilTypes[13])
	if err := r.finishRecord(); err != nil {
		return nil, err
	}

//line gbsave.gw:169

//line gbsave.gw:393
	if f.String('\n') != "* Vertices" {
		return nil, gbgraph.SyntaxError + 3 // introductory line for vertices is missing
	}
	f.NextLine()
	for i := range g.Vertices {
		v := &g.Vertices[i]
		v.Name = r.fillin('S').S
		v.Arcs = r.fillin('A').A
		v.U = r.fillin(utilTypes[0])
		v.V = r.fillin(utilTypes[1])
		v.W = r.fillin(utilTypes[2])
		v.X = r.fillin(utilTypes[3])
		v.Y = r.fillin(utilTypes[4])
		v.Z = r.fillin(utilTypes[5])
		if err := r.finishRecord(); err != nil {
			return nil, err
		}
	}

//line gbsave.gw:170

//line gbsave.gw:413
	if f.String('\n') != "* Arcs" {
		return nil, gbgraph.SyntaxError + 4 // introductory line for arcs is missing
	}
	f.NextLine()
	for i := range arcs {
		a := &arcs[i]
		a.Tip = r.fillin('V').V
		a.Next = r.fillin('A').A
		a.Len = r.fillin('I').I
		a.A = r.fillin(utilTypes[6])
		a.B = r.fillin(utilTypes[7])
		if err := r.finishRecord(); err != nil {
			return nil, err
		}
	}

//line gbsave.gw:171

//line gbsave.gw:430
	var s int64
	if k, _ := fmt.Sscanf(f.String('\n'), "* Checksum %d", &s); k != 1 {
		return nil, gbgraph.SyntaxError + 5 // checksum line is missing
	}
	if f.RawClose() != s && s >= 0 {
		return nil, gbgraph.LateDataFault // checksum does not match
	}

//line gbsave.gw:172

//line gbsave.gw:456
	tail := make(map[*gbgraph.Arc]*gbgraph.Vertex, m)
	for i := range g.Vertices {
		v := &g.Vertices[i]
		for a := v.Arcs; a != nil && tail[a] == nil; a = a.Next {
			tail[a] = v
		}
	}
	for i := 1; i < len(arcs); i++ {
		a, b := &arcs[i-1], &arcs[i]
		if tail[a] != nil && a.Partner == nil && a.Tip == tail[b] && b.Tip == tail[a] {
			a.Partner, b.Partner = b, a
		}
	}

//line gbsave.gw:475
	store := make([]*gbgraph.Arc, m)
	for i := range arcs {
		store[i] = &arcs[i]
	}
	g.SetArcStore(store)

//line gbsave.gw:173
	return g, nil
}

//line gbsave.gw:263
func (r *reader) fillin(t byte) (l gbgraph.Util) {
	if r.err != nil || t == 'Z' {
		return
	}
	if r.commaExpected {
		if r.f.Char() != ',' {
			r.err = gbgraph.SyntaxError - 1 // missing comma
			return
		}
		if r.f.Char() == '\n' {
			r.f.NextLine()
		} else {
			r.f.Backup()
		}
	}
	r.commaExpected = true
	c := r.f.Char() // character just read
	switch t {
	case 'I':

//line gbsave.gw:294
		if c == '-' {
			l.I = -r.f.Number(10)
		} else {
			r.f.Backup()
			l.I = r.f.Number(10)
		}

//line gbsave.gw:283
	case 'V':

//line gbsave.gw:306
		switch c {
		case 'V':
			if k := r.f.Number(10); k < int64(len(r.verts)) {
				l.V = &r.verts[k]
			} else {
				r.err = gbgraph.SyntaxError - 2 // vertex address too big
			}
		case '0': // |l.V| is already |nil|
		case '1':
			l.V, l.I = gbgraph.One, 1
		default:
			r.err = gbgraph.SyntaxError - 3 // vertex numeric address illegal
		}

//line gbsave.gw:285
	case 'S':

//line gbsave.gw:334
		if c != '"' {
			r.err = gbgraph.SyntaxError - 6 // missing quotes at beginning of string
		} else if s, ok := r.restOfString(); ok {
			l.S = s
		} else {
			r.err = gbgraph.SyntaxError - 7 // missing quotes at end of string
		}

//line gbsave.gw:287
	case 'A':

//line gbsave.gw:321
		switch c {
		case 'A':
			if k := r.f.Number(10); k < int64(len(r.arcs)) {
				l.A = &r.arcs[k]
			} else {
				r.err = gbgraph.SyntaxError - 4 // arc address too big
			}
		case '0': // |l.A| is already |nil|
		default:
			r.err = gbgraph.SyntaxError - 5 // arc numeric address illegal
		}

//line gbsave.gw:289
	}
	return
}

//line gbsave.gw:349
func (r *reader) restOfString() (string, bool) {
	var sb strings.Builder
	for {
		s := r.f.String('"')
		part, broken := strings.CutSuffix(s, "\\\n")
		sb.WriteString(part)
		if !broken {
			break
		}
		r.f.NextLine() // splice a broken string together
	}
	return sb.String(), r.f.Char() == '"'
}

//line gbsave.gw:367
func (r *reader) finishRecord() error {
	if r.err == nil && r.f.Char() != '\n' {
		r.err = gbgraph.SyntaxError - 8 // garbage present
	}
	r.f.NextLine()
	r.commaExpected = false
	return r.err
}

//line gbsave.gw:507
func (e Anomalies) Error() string {
	if e < 0 {
		return fmt.Sprintf("gbsave: can't save the graph (error code %d)", int64(e))
	}
	return fmt.Sprintf("gbsave: the graph had to be changed (anomalies %#x)", int64(e))
}

//line gbsave.gw:538
func SaveGraph(g *gbgraph.Graph, filename string) error {
	if g == nil || g.Vertices == nil {
		return Anomalies(-1) // where is |g|?
	}
	file, err := os.Create(filename)
	if err != nil {
		return Anomalies(-2) // oops, the operating system won't cooperate
	}
	w := &writer{g: g, out: bufio.NewWriter(file)}

//line gbsave.gw:588
	arcs := g.ArcRecords()
	w.arcNo = make(map[*gbgraph.Arc]int64, len(arcs))
	for i, a := range arcs {
		if a != nil {
			w.arcNo[a] = int64(i)
		}
	}

//line gbsave.gw:548

//line gbsave.gw:632
	utilTypes := []byte(g.UtilTypes)
	for i, c := range utilTypes {
		if strings.IndexByte("ZIVSA", c) < 0 {
			utilTypes[i] = 'Z'
		}
	}
	fmt.Fprintf(w.out, "* GraphBase graph (util_types %s,%dV,%dA)\n",
		utilTypes, len(g.Vertices), len(arcs))

//line gbsave.gw:743
	id := g.ID
	if len(id) > maxSvID {
		id = id[:maxSvID]
		w.anomalies |= stringTooLong
	}
	w.trans(gbgraph.Util{S: id}, 'S')
	w.trans(gbgraph.Util{I: g.N}, 'I')
	w.trans(gbgraph.Util{I: g.M}, 'I')
	w.trans(g.UU, g.UtilTypes[8])
	w.trans(g.VV, g.UtilTypes[9])
	w.trans(g.WW, g.UtilTypes[10])
	w.trans(g.XX, g.UtilTypes[11])
	w.trans(g.YY, g.UtilTypes[12])
	w.trans(g.ZZ, g.UtilTypes[13])
	w.flushout()

//line gbsave.gw:760
	w.out.WriteString("* Vertices\n")
	for i := range g.Vertices {
		v := &g.Vertices[i]
		w.commaExpected = false
		w.trans(gbgraph.Util{S: v.Name}, 'S')
		w.trans(gbgraph.Util{A: v.Arcs}, 'A')
		w.trans(v.U, g.UtilTypes[0])
		w.trans(v.V, g.UtilTypes[1])
		w.trans(v.W, g.UtilTypes[2])
		w.trans(v.X, g.UtilTypes[3])
		w.trans(v.Y, g.UtilTypes[4])
		w.trans(v.Z, g.UtilTypes[5])
		w.flushout()
	}

//line gbsave.gw:778
	w.out.WriteString("* Arcs\n")
	for _, a := range arcs {
		if a == nil {
			a = new(gbgraph.Arc) // all fields are zero
		}
		w.commaExpected = false
		w.trans(gbgraph.Util{V: a.Tip}, 'V')
		w.trans(gbgraph.Util{A: a.Next}, 'A')
		w.trans(gbgraph.Util{I: a.Len}, 'I')
		w.trans(a.A, g.UtilTypes[6])
		w.trans(a.B, g.UtilTypes[7])
		w.flushout()
	}

//line gbsave.gw:793
	fmt.Fprintf(w.out, "* Checksum %d\n", w.magic)

//line gbsave.gw:549

//line gbsave.gw:799
	if w.anomalies != 0 {
		w.out.WriteString("> WARNING: I had trouble making this file from the given graph!\n")
		if w.anomalies&badTypeCode != 0 {
			w.out.WriteString(">> The original util_types had to be corrected.\n")
		}
		if w.anomalies&ignoredData != 0 {
			w.out.WriteString(">> Some data suppressed by Z format was actually nonzero.\n")
		}
		if w.anomalies&stringTooLong != 0 {
			w.out.WriteString(">> At least one long string had to be truncated.\n")
		}
		if w.anomalies&badStringChar != 0 {
			w.out.WriteString(">> At least one string character had to be changed to '?'.\n")
		}

//line gbsave.gw:819
		if w.anomalies&addrNotInDataArea != 0 {
			w.out.WriteString(">> At least one pointer led out of the data area.\n")
			w.out.WriteString(">>  (Pointers to improper data have been changed to 0.)\n")
		}

//line gbsave.gw:814
		w.out.WriteString("> You should be able to read this file with restore_graph,\n")
		w.out.WriteString("> but the graph you get won't be exactly like the original.\n")
	}

//line gbsave.gw:550
	if errors.Join(w.out.Flush(), file.Close()) != nil {
		return Anomalies(-3)
	}
	if w.anomalies != 0 {
		return w.anomalies
	}
	return nil
}

//line gbsave.gw:611
func (w *writer) flushout() { // output the buffer to the file
	w.buf = append(w.buf, '\n')
	w.magic = gbio.NewChecksum(string(w.buf), w.magic)
	w.out.Write(w.buf)
	w.buf = w.buf[:0]
}

//line gbsave.gw:647
func (w *writer) trans(l gbgraph.Util, t byte) {
	item := "0" // |nil| will be the default
	switch t {
	default:
		w.anomalies |= badTypeCode
		fallthrough
	case 'Z':
		if l != (gbgraph.Util{}) {
			w.anomalies |= ignoredData
		}
		return
	case 'I':
		item = strconv.FormatInt(l.I, 10)
	case 'S':

//line gbsave.gw:702
		s := []byte(l.S)
		if len(s) > maxSvString {
			s = s[:maxSvString]
			w.anomalies |= stringTooLong
		}
		for i, c := range s {
			if c == '"' || c == '\n' || c == '\\' || gbio.ImapOrd(c) == unexpectedChar {
				w.anomalies |= badStringChar
				s[i] = '?'
			}
		}
		item = `"` + string(s) + `"`

//line gbsave.gw:662
	case 'V':

//line gbsave.gw:678
		if l.V == gbgraph.One || l.V == nil && l.I == 1 {
			item = "1"
		} else if l.V != nil {
			if k := w.g.Index(l.V); k < int64(len(w.g.Vertices)) {
				item = "V" + strconv.FormatInt(k, 10)
			} else {
				w.anomalies |= addrNotInDataArea
			}
		}

//line gbsave.gw:664
	case 'A':

//line gbsave.gw:689
		if l.A != nil {
			if k, ok := w.arcNo[l.A]; ok {
				item = "A" + strconv.FormatInt(k, 10)
			} else {
				w.anomalies |= addrNotInDataArea
			}
		}

//line gbsave.gw:666
	}
	if w.commaExpected {
		w.buf = append(w.buf, ',')
	}
	w.commaExpected = true

//line gbsave.gw:724
	if len(w.buf)+len(item) > 78 {
		if len(item) <= 78 {
			w.flushout()
		} else {
			if len(w.buf) > 77 {
				w.flushout() // no room for initial \.{\char`\"}
			}
			for len(w.buf)+len(item) > 78 {
				k := 78 - len(w.buf)
				w.buf = append(w.buf, item[:k]...)
				w.buf = append(w.buf, '\\')
				w.flushout()
				item = item[k:]
			}
		}
	}
	w.buf = append(w.buf, item...)

//line gbsave.gw:672
}
