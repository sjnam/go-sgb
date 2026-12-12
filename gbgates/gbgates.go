//line gbgates/gbgates.gw:189
package gbgates

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/sjnam/go-sgb/gbflip"  // we will use the {\sc GB\_\,FLIP} routines for random numbers
	"github.com/sjnam/go-sgb/gbgraph" // and we will use the {\sc GB\_\,GRAPH} data structures
)

//line gbgates/gbgates.gw:89
const (
	AND = '&'
	OR  = '|'
	NOT = '~'
	XOR = '^'

//line gbgates/gbgates.gw:94
)

//line gbgates/gbgates.gw:417
type builder struct {
	*gbgraph.Graph
	nextVert int64  // index of the first vertex not yet assigned a name
	prefix   string // prefix string for vertex names
	count    int64  // serial number for vertex names; negative if they aren't to be numbered
}

//line gbgates/gbgates.gw:457
const delay = 100

//line gbgates/gbgates.gw:97
func IsBoolean(v *gbgraph.Vertex) bool { return v == nil || v == gbgraph.One } // is it constant?

func TheBoolean(v *gbgraph.Vertex) int64 { // if so, this is its value
	if v == nil {
		return 0
	}
	return 1
}

func TipValue(v *gbgraph.Vertex) int64 {
	if IsBoolean(v) {
		return TheBoolean(v)
	}
	return v.X.I
}

//line gbgates/gbgates.gw:425
func (b *builder) newVert(t int64) *gbgraph.Vertex { // |t| is the type of the new gate
	v := &b.Vertices[b.nextVert]
	b.nextVert++
	v.Name = b.prefix
	if b.count >= 0 {
		v.Name += strconv.FormatInt(b.count, 10)
		b.count++
	}
	v.Y.I = t
	return v
}

//line gbgates/gbgates.gw:448
func (b *builder) makeGate(t int64, args ...*gbgraph.Vertex) *gbgraph.Vertex {
	v := b.newVert(t)
	for _, u := range args {
		b.NewArc(v, u, delay)
	}
	return v
}

//line gbgates/gbgates.gw:465
func (b *builder) comp(v *gbgraph.Vertex) *gbgraph.Vertex {
	if v.W.V != nil {
		return v.W.V
	}
	u := &b.Vertices[b.nextVert]
	b.nextVert++
	u.W.V, v.W.V = v, u
	u.Name = v.Name + "~"
	u.Y.I = NOT
	b.NewArc(u, v, 1)
	return u
}

func (b *builder) evenComp(s int64, v *gbgraph.Vertex) *gbgraph.Vertex {
	if s&1 != 0 {
		return v
	}
	return b.comp(v)
}

//line gbgates/gbgates.gw:490
func (b *builder) makeXor(u, v *gbgraph.Vertex) *gbgraph.Vertex {
	t1 := b.makeGate(AND, u, b.comp(v))
	t2 := b.makeGate(AND, b.comp(u), v)
	return b.makeGate(OR, t1, t2)
}

//line gbgates/gbgates.gw:557
func (b *builder) newVerts(n, t int64) []gbgraph.Vertex { // |n| new gates of type |t|
	for range n {
		b.newVert(t)
	}
	return b.Vertices[b.nextVert-n : b.nextVert]
}

//line gbgates/gbgates.gw:839
func (b *builder) newOutput(t int64, u, v *gbgraph.Vertex) {
	a := b.VirginArc()
	a.Tip = b.makeGate(t, u, v)
	a.Next = b.ZZ.A
	b.ZZ.A = a
}

//line gbgates/gbgates.gw:870
func (b *builder) makeAdder(n int, // number of bits
	x, y []*gbgraph.Vertex, // input gates
	z []*gbgraph.Vertex, // output gates
	carry *gbgraph.Vertex, // add this to |y|, unless it's null
	add bool) { // should we add or subtract?
	k := 0
	if carry == nil {
		z[0] = b.makeXor(x[0], y[0])

//line gbgates/gbgates.gw:901
		xk := x[k]
		if !add {
			xk = b.comp(xk)
		}

//line gbgates/gbgates.gw:879
		carry = b.makeGate(AND, xk, y[0])
		k = 1
	}
	for ; k < n; k++ {
		b.comp(x[k])
		b.comp(y[k])
		b.comp(carry) // generate inverse gates
		z[k] = b.makeGate(OR,
			b.makeGate(AND, x[k], b.comp(y[k]), b.comp(carry)),
			b.makeGate(AND, b.comp(x[k]), y[k], b.comp(carry)),
			b.makeGate(AND, b.comp(x[k]), b.comp(y[k]), carry),
			b.makeGate(AND, x[k], y[k], carry))

//line gbgates/gbgates.gw:901
		xk := x[k]
		if !add {
			xk = b.comp(xk)
		}

//line gbgates/gbgates.gw:892
		carry = b.makeGate(OR,
			b.makeGate(AND, xk, y[k]),
			b.makeGate(AND, xk, carry),
			b.makeGate(AND, y[k], carry))
	}
	z[n] = carry
}

//line gbgates/gbgates.gw:1183
func reduce(g *gbgraph.Graph) *gbgraph.Graph {
	sentinel := &g.Vertices[g.N] // end of the vertices
	for k := range g.N {
		g.Vertices[k].X.V = &g.Vertices[k+1]
	}
	var latches []*gbgraph.Vertex // the latches that haven't become constant
	for {
		latches = latches[:0]
		for v := &g.Vertices[0]; v != sentinel; v = v.X.V {

//line gbgates/gbgates.gw:1221
			switch v.Y.I {
			case 'L':
				latches = append(latches, v)
			case '=':
				if u := v.Z.V; u.Y.I == '=' {
					v.Z.V = u.Z.V
				} else if u.Y.I == 'C' {
					v.Y.I, v.Z.I = 'C', u.Z.I
				}
			case NOT:

//line gbgates/gbgates.gw:1242
				u := v.Arcs.Tip

//line gbgates/gbgates.gw:1254
				if u.Y.I == '=' {
					u = u.Z.V
				}

//line gbgates/gbgates.gw:1244
				if u.Y.I == 'C' {
					v.Y.I, v.Z.I, v.Arcs = 'C', 1-u.Z.I, nil
				} else if u.W.V != nil { // this inverse already computed
					v.Y.I, v.Z.V, v.Arcs = '=', u.W.V, nil
				} else {
					v.Arcs.Tip = u
					u.W.V, v.W.V = v, u
				}

//line gbgates/gbgates.gw:1232
			case AND, OR:

//line gbgates/gbgates.gw:1262
				dominant := int64(0) // any argument with this constant value determines the result
				if v.Y.I == OR {
					dominant = 1
				}
				dominated := false
				var args []*gbgraph.Arc // the arguments that survive
				for a := range v.AllArcs() {
					u := a.Tip

//line gbgates/gbgates.gw:1254
					if u.Y.I == '=' {
						u = u.Z.V
					}

//line gbgates/gbgates.gw:1271
					a.Tip = u
					if u.Y.I == 'C' {
						dominated = dominated || u.Z.I == dominant
					} else if !slices.ContainsFunc(args, func(b *gbgraph.Arc) bool { return b.Tip == u }) {
						dominated = dominated ||
							slices.ContainsFunc(args, func(b *gbgraph.Arc) bool { return b.Tip == u.W.V })
						args = append(args, a)
					}
				}
				if dominated {
					v.Y.I, v.Z.I, v.Arcs = 'C', dominant, nil
				} else if len(args) == 0 {
					v.Y.I, v.Z.I, v.Arcs = 'C', 1-dominant, nil
				} else {

//line gbgates/gbgates.gw:1291
					if len(args) == 1 {
						v.Y.I, v.Z.V, v.Arcs = '=', args[0].Tip, nil
					} else {
						v.Arcs = nil
						for _, a := range slices.Backward(args) {
							a.Next, v.Arcs = v.Arcs, a
						}
					}

//line gbgates/gbgates.gw:1286
				}

//line gbgates/gbgates.gw:1234
			case XOR:

//line gbgates/gbgates.gw:1309
				cmp := int64(0)         // should the result be complemented?
				var args []*gbgraph.Arc // the arguments that survive
				for a := range v.AllArcs() {
					u := a.Tip

//line gbgates/gbgates.gw:1254
					if u.Y.I == '=' {
						u = u.Z.V
					}

//line gbgates/gbgates.gw:1314
					a.Tip = u
					if u.Y.I == 'C' {
						cmp ^= u.Z.I
						continue
					}
					k := slices.IndexFunc(args, func(b *gbgraph.Arc) bool { return b.Tip == u || b.Tip == u.W.V })
					if k < 0 {
						args = append(args, a)
					} else {
						if args[k].Tip != u {
							cmp ^= 1
						}
						args = slices.Delete(args, k, k+1)
					}
				}
				if len(args) == 0 {
					v.Y.I, v.Z.I, v.Arcs = 'C', cmp, nil
				} else {
					if cmp != 0 {

//line gbgates/gbgates.gw:1339
						k := slices.IndexFunc(args, func(b *gbgraph.Arc) bool { return b.Tip.W.V != nil })
						if k < 0 { // oops, no complement is already known
							k = len(args) - 1
							u := args[k].Tip

//line gbgates/gbgates.gw:1362
							w := &gbgraph.Vertex{Name: u.Name + "~"}
							w.Y.I = NOT
							w.Arcs = &gbgraph.Arc{Tip: u, Len: delay}
							w.W.V, u.W.V = u, w
							w.X.V, u.X.V = u.X.V, w

//line gbgates/gbgates.gw:1344
						}
						args[k].Tip = args[k].Tip.W.V

//line gbgates/gbgates.gw:1334
					}

//line gbgates/gbgates.gw:1291
					if len(args) == 1 {
						v.Y.I, v.Z.V, v.Arcs = '=', args[0].Tip, nil
					} else {
						v.Arcs = nil
						for _, a := range slices.Backward(args) {
							a.Next, v.Arcs = v.Arcs, a
						}
					}

//line gbgates/gbgates.gw:1336
				}

//line gbgates/gbgates.gw:1236
			}
			if v.Y.I != NOT {
				v.W.V = nil // this field will point to the complement, if computed later
			}

//line gbgates/gbgates.gw:1193
		}

//line gbgates/gbgates.gw:1202
		noConstantsYet := true
		for _, v := range latches {
			u := v.Z.V // the gate whose value will be latched
			if u.Y.I == '=' {
				v.Z.V = u.Z.V
			} else if u.Y.I == 'C' {
				v.Y.I, v.Z.I = 'C', u.Z.I
				noConstantsYet = false
			}
		}
		if noConstantsYet {
			break
		}

//line gbgates/gbgates.gw:1195
	}

//line gbgates/gbgates.gw:1374
	for v := &g.Vertices[0]; v != sentinel; v = v.X.V {
		v.W.V = nil
	}
	for a := g.ZZ.A; a != nil; a = a.Next {
		if IsBoolean(a.Tip) {
			continue
		}
		u := a.Tip

//line gbgates/gbgates.gw:1254
		if u.Y.I == '=' {
			u = u.Z.V
		}

//line gbgates/gbgates.gw:1383
		a.Tip = u
		if u.Y.I == 'C' { // this output is constant, so make it boolean
			a.Tip = nil
			if u.Z.I != 0 {
				a.Tip = gbgraph.One
			}
		} else if u.W.V == nil {

//line gbgates/gbgates.gw:1395
			u.W.V = sentinel
			for v := u; v != sentinel; { // |v| represents the top of the stack of nodes to be marked
				top := v.W.V
				if v.Y.I == 'L' && v.Z.V.W.V == nil { // latch vertices have a ``hidden'' dependency
					v.Z.V.W.V, top = top, v.Z.V
				}
				for b := range v.AllArcs() {
					if b.Tip.W.V == nil {
						b.Tip.W.V, top = top, b.Tip
					}
				}
				v = top
			}

//line gbgates/gbgates.gw:1391
		}
	}

//line gbgates/gbgates.gw:1197

//line gbgates/gbgates.gw:1458
	n := int64(0)
	for v := &g.Vertices[0]; v != sentinel; v = v.X.V {
		v.U.I = 0
	}
	for v := &g.Vertices[0]; v != sentinel; v = v.X.V {
		if v.W.V != nil {
			if v.Y.I == 'L' && v.Z.V.U.I != 0 {
				n++ // latched input value will get a special gate
			}
			n++
			v.U.I = n
		}
	}

//line gbgates/gbgates.gw:1414
	b := &builder{Graph: gbgraph.NewGraph(n)}
	b.ID = g.ID
	b.UtilTypes = "ZZZIIVZZZZZZZA"
	latches = latches[:0]
	for v := &g.Vertices[0]; v != sentinel; v = v.X.V {
		if v.W.V != nil { // yes, |v| is marked
			b.prefix, b.count = v.Name, -1
			u := b.newVert(v.Y.I)
			v.W.V = u // make note of where we've copied it
			for _, a := range slices.Backward(slices.Collect(v.AllArcs())) {
				b.NewArc(u, a.Tip.W.V, a.Len)
			}
			if v.Y.I == 'L' {
				latches = append(latches, v)
			}
		}
	}

//line gbgates/gbgates.gw:1473
	for _, v := range slices.Backward(latches) {
		u := v.W.V // the copy of a latch
		u.Z.V = v.Z.V.W.V
		if b.Index(u.Z.V) < b.Index(u) {

//line gbgates/gbgates.gw:1490
			w := u.Z.V // the input gate that should be copied for latching
			b.prefix, b.count = w.Name+">"+u.Name, -1
			u.Z.V = b.makeGate(OR, w, w)

//line gbgates/gbgates.gw:1478
		}
	}

//line gbgates/gbgates.gw:1437
	var outs []*gbgraph.Arc
	for a := g.ZZ.A; a != nil; a = a.Next {
		outs = append(outs, a)
	}
	for _, a := range slices.Backward(outs) {
		c := b.VirginArc()
		c.Tip = a.Tip
		if !IsBoolean(a.Tip) {
			c.Tip = a.Tip.W.V
		}
		c.Next, b.ZZ.A = b.ZZ.A, c
	}

//line gbgates/gbgates.gw:1198
	return b.Graph
}

//line gbgates/gbgates.gw:132
func GateEval(g *gbgraph.Graph, // graph with gates as vertices
	inVec string) (string, int64) { // string for input values, or empty
	if g == nil {
		return "", -2 // no graph supplied!
	}
	k := int64(0) // the index of the current vertex of interest

//line gbgates/gbgates.gw:149
	for ; k < int64(len(inVec)) && k < g.N; k++ {
		g.Vertices[k].X.I = int64(inVec[k] - '0')
	}

//line gbgates/gbgates.gw:139
	for ; k < g.N; k++ {
		v := &g.Vertices[k]
		var t int64 // boolean value being computed

//line gbgates/gbgates.gw:161
		switch v.Y.I { // branch on type of gate
		case 'I':
			continue // this input gate's value should be externally set
		case 'L':
			t = v.Z.V.X.I
		case AND:
			t = 1
			for a := range v.AllArcs() {
				t &= a.Tip.X.I
			}
		case OR:
			for a := range v.AllArcs() {
				t |= a.Tip.X.I
			}
		case XOR:
			for a := range v.AllArcs() {
				t ^= a.Tip.X.I
			}
		case NOT:
			t = 1 - v.Arcs.Tip.X.I
		default:
			return "", -1 // unknown gate type!
		}

//line gbgates/gbgates.gw:143
		v.X.I = t // assign the computed value
	}

//line gbgates/gbgates.gw:154
	var outVec []byte
	for a := g.ZZ.A; a != nil; a = a.Next {
		outVec = append(outVec, '0'+byte(TipValue(a.Tip)))
	}
	return string(outVec), 0

//line gbgates/gbgates.gw:146
}

//line gbgates/gbgates.gw:1124
func PrintGates(out io.Writer, g *gbgraph.Graph) {
	for v := range g.AllVertices() {

//line gbgates/gbgates.gw:1138
		fmt.Fprintf(out, "%s = ", v.Name)
		switch v.Y.I {
		case 'I':
			fmt.Fprint(out, "input")
		case 'L':
			fmt.Fprint(out, "latch")
			if v.Z.V != nil {
				fmt.Fprintf(out, "ed %s", v.Z.V.Name)
			}
		case NOT:
			fmt.Fprint(out, "~ ")
		case 'C':
			fmt.Fprintf(out, "constant %d", v.Z.I)
		case '=':
			fmt.Fprintf(out, "copy of %s", v.Z.V.Name)
		}
		for a := range v.AllArcs() {
			if a != v.Arcs {
				fmt.Fprintf(out, " %c ", v.Y.I)
			}
			fmt.Fprint(out, a.Tip.Name)
		}
		fmt.Fprintln(out)

//line gbgates/gbgates.gw:1127
	}
	for a := g.ZZ.A; a != nil; a = a.Next {
		if IsBoolean(a.Tip) {
			fmt.Fprintf(out, "Output %d\n", TheBoolean(a.Tip))
		} else {
			fmt.Fprintf(out, "Output %s\n", a.Tip.Name)
		}
	}
}

//line gbgates/gbgates.gw:226
func Risc(regs int64) (*gbgraph.Graph, error) { // |regs| is the number of registers supported

//line gbgates/gbgates.gw:522
	var runBit *gbgraph.Vertex   // the \.{RUN} input
	var mem [16]*gbgraph.Vertex  // 16 bits of input from read-only memory
	var prog []gbgraph.Vertex    // 10 bits in the program register
	var sign *gbgraph.Vertex     // the latched value of \.S
	var nonzero *gbgraph.Vertex  // the latched value of \.N
	var carry *gbgraph.Vertex    // the latched value of \.K
	var overflow *gbgraph.Vertex // the latched value of \.V
	var extra *gbgraph.Vertex    // latched status bit: are we doing an extra memory cycle?
	var reg [16][]gbgraph.Vertex // the 16 bits of a given register, least significant first

//line gbgates/gbgates.gw:575
	var tmp [16]*gbgraph.Vertex // holding places for partial results
	var imm *gbgraph.Vertex     // is the source value immediate (a given constant)?
	var rel *gbgraph.Vertex     // is the source value relative to the current destination register?
	var dir *gbgraph.Vertex     // should the source value be fetched directly from a source register?
	var ind *gbgraph.Vertex     // should the source value be fetched indirectly from memory?
	var op *gbgraph.Vertex      // least significant bit of \.{OP}
	var cond *gbgraph.Vertex    // most significant bit of \.{OP}
	var mod [4]*gbgraph.Vertex  // the \.{MOD} bits
	var dest [4]*gbgraph.Vertex // the \.{DST} bits

//line gbgates/gbgates.gw:645
	var destMatch [16]*gbgraph.Vertex   // |destMatch[r]==1| iff $\.{DST}=r$
	var oldDest [16]*gbgraph.Vertex     // contents of destination register before operation
	var oldSrc [16]*gbgraph.Vertex      // contents of source register before operation
	var incDest [16]*gbgraph.Vertex     // |oldDest| plus the \.{SRC} field
	var source [16]*gbgraph.Vertex      // source value for the operation
	var log [16]*gbgraph.Vertex         // result of general logic operation
	var shift [18]*gbgraph.Vertex       // result of shift operation, with carry and overflow
	var sum [18]*gbgraph.Vertex         // |oldDest| plus |source| plus optional carry
	var diff [18]*gbgraph.Vertex        // |oldDest| minus |source| minus optional borrow
	var nextLoc [16]*gbgraph.Vertex     // contents of register 0, plus 1
	var nextNextLoc [16]*gbgraph.Vertex // contents of register 0, plus 2
	var result [18]*gbgraph.Vertex      // result of operating on |oldDest| and |source|

//line gbgates/gbgates.gw:684
	var change *gbgraph.Vertex // is the destination register supposed to change?

//line gbgates/gbgates.gw:755
	var jump *gbgraph.Vertex   // is this command a \.{JUMP}, assuming |cond| is false?
	var nextra *gbgraph.Vertex // must we take an extra cycle?
	var nzs *gbgraph.Vertex    // is the \.{SRC} field nonzero?
	var nzd *gbgraph.Vertex    // is the \.{DST} field nonzero?

//line gbgates/gbgates.gw:847
	var skip *gbgraph.Vertex    // are we skipping a conditional load operation?
	var hop *gbgraph.Vertex     // are we doing a \.{JUMP}?
	var normal *gbgraph.Vertex  // is this a case where register 0 is simply incremented?
	var special *gbgraph.Vertex // is this a case where register 0 and the memory address register will not coincide?

//line gbgates/gbgates.gw:228

//line gbgates/gbgates.gw:499
	if regs < 2 || regs > 16 {
		regs = 16
	}
	b := &builder{Graph: gbgraph.NewGraph(1400 + 115*regs)}
	b.ID = fmt.Sprintf("risc(%d)", regs)
	b.UtilTypes = "ZZZIIVZZZZZZZA"

//line gbgates/gbgates.gw:229

//line gbgates/gbgates.gw:533
	b.prefix, b.count = "RUN", -1
	runBit = b.newVert('I')
	b.prefix, b.count = "M", 0
	for k := range mem {
		mem[k] = b.newVert('I')
	}
	b.prefix, b.count = "P", 0
	prog = b.newVerts(10, 'L')
	b.prefix, b.count = "S", -1
	sign = b.newVert('L')
	b.prefix = "N"
	nonzero = b.newVert('L')
	b.prefix = "K"
	carry = b.newVert('L')
	b.prefix = "V"
	overflow = b.newVert('L')
	b.prefix = "X"
	extra = b.newVert('L')
	for r := range regs {
		b.prefix, b.count = fmt.Sprintf("R%d:", r), 0
		reg[r] = b.newVerts(16, 'L')
	}

//line gbgates/gbgates.gw:750
	latchit := func(u, latch *gbgraph.Vertex) {
		latch.Z.V = b.makeGate(AND, u, runBit) // |u&runBit| is new value for |latch|
	}

//line gbgates/gbgates.gw:591
	b.prefix, b.count = "D", 0
	imm = b.makeGate(AND, b.comp(extra), b.comp(mem[4]), b.comp(mem[5])) // $\.A=0$
	rel = b.makeGate(AND, b.comp(extra), mem[4], b.comp(mem[5]))         // $\.A=1$
	dir = b.makeGate(AND, b.comp(extra), b.comp(mem[4]), mem[5])         // $\.A=2$
	ind = b.makeGate(AND, b.comp(extra), mem[4], mem[5])                 // $\.A=3$
	op = b.makeGate(OR, b.makeGate(AND, extra, &prog[0]), b.makeGate(AND, b.comp(extra), mem[6]))
	cond = b.makeGate(OR, b.makeGate(AND, extra, &prog[1]), b.makeGate(AND, b.comp(extra), mem[7]))
	for k := range 4 {
		mod[k] = b.makeGate(OR, b.makeGate(AND, extra, &prog[2+k]),
			b.makeGate(AND, b.comp(extra), mem[8+k]))
		dest[k] = b.makeGate(OR, b.makeGate(AND, extra, &prog[6+k]),
			b.makeGate(AND, b.comp(extra), mem[12+k]))
	}

//line gbgates/gbgates.gw:606
	b.prefix, b.count = "F", 0

//line gbgates/gbgates.gw:624
	for r := range regs {
		destMatch[r] = b.makeGate(AND, b.evenComp(r, dest[0]), b.evenComp(r>>1, dest[1]),
			b.evenComp(r>>2, dest[2]), b.evenComp(r>>3, dest[3]))
	}
	for k := range 16 {
		for r := range regs {
			tmp[r] = b.makeGate(AND, destMatch[r], &reg[r][k])
		}
		oldDest[k] = b.makeGate(OR, tmp[:regs]...)
	}

//line gbgates/gbgates.gw:636
	for k := range 16 {
		for r := range regs {
			tmp[r] = b.makeGate(AND, &reg[r][k], b.evenComp(r, mem[0]), b.evenComp(r>>1, mem[1]),
				b.evenComp(r>>2, mem[2]), b.evenComp(r>>3, mem[3]))
		}
		oldSrc[k] = b.makeGate(OR, tmp[:regs]...)
	}

//line gbgates/gbgates.gw:912
	b.makeAdder(4, oldDest[:], mem[:], incDest[:], nil, true)
	up := b.makeGate(AND, incDest[4], b.comp(mem[3]))   // remaining bits must increase
	down := b.makeGate(AND, b.comp(incDest[4]), mem[3]) // remaining bits must decrease
	for k := 4; ; k++ {
		b.comp(up)
		b.comp(down)
		incDest[k] = b.makeGate(OR,
			b.makeGate(AND, b.comp(oldDest[k]), up),
			b.makeGate(AND, b.comp(oldDest[k]), down),
			b.makeGate(AND, oldDest[k], b.comp(up), b.comp(down)))
		if k == 15 {
			break
		}
		up = b.makeGate(AND, up, oldDest[k])
		down = b.makeGate(AND, down, b.comp(oldDest[k]))
	}

//line gbgates/gbgates.gw:610
	for k := range 16 {
		source[k] = b.makeGate(OR,
			b.makeGate(AND, imm, mem[min(k, 3)]),
			b.makeGate(AND, rel, incDest[k]),
			b.makeGate(AND, dir, oldSrc[k]),
			b.makeGate(AND, extra, mem[k]))
	}

//line gbgates/gbgates.gw:659
	b.prefix, b.count = "L", 0
	for k := range 16 {
		log[k] = b.makeGate(OR,
			b.makeGate(AND, mod[0], b.comp(oldDest[k]), b.comp(source[k])),
			b.makeGate(AND, mod[1], b.comp(oldDest[k]), source[k]),
			b.makeGate(AND, mod[2], oldDest[k], b.comp(source[k])),
			b.makeGate(AND, mod[3], oldDest[k], source[k]))
	}

//line gbgates/gbgates.gw:669
	b.prefix, b.count = "C", 0
	tmp[0] = b.makeGate(OR,
		b.makeGate(AND, mod[0], b.comp(sign), b.comp(nonzero)),
		b.makeGate(AND, mod[1], b.comp(sign), nonzero),
		b.makeGate(AND, mod[2], sign, b.comp(nonzero)),
		b.makeGate(AND, mod[3], sign, nonzero))
	tmp[1] = b.makeGate(OR,
		b.makeGate(AND, mod[0], b.comp(carry), b.comp(overflow)),
		b.makeGate(AND, mod[1], b.comp(carry), overflow),
		b.makeGate(AND, mod[2], carry, b.comp(overflow)),
		b.makeGate(AND, mod[3], carry, overflow))
	change = b.makeGate(OR, b.comp(cond),
		b.makeGate(AND, tmp[0], b.comp(op)), b.makeGate(AND, tmp[1], op))

//line gbgates/gbgates.gw:933
	b.prefix, b.count = "A", 0

//line gbgates/gbgates.gw:945
	for k := range 16 {
		var t [4]*gbgraph.Vertex // results of shifting left 1, left 4, right 1, right 4
		if k == 0 {
			t[0] = b.makeGate(AND, source[15], mod[0], b.comp(mod[1]), b.comp(mod[2]))
		} else {
			t[0] = b.makeGate(AND, source[k-1], b.comp(mod[1]), b.comp(mod[2]))
		}
		if k < 4 {
			t[1] = b.makeGate(AND, source[k+12], mod[0], mod[1], b.comp(mod[2]))
		} else {
			t[1] = b.makeGate(AND, source[k-4], mod[1], b.comp(mod[2]))
		}
		if k == 15 {
			t[2] = b.makeGate(AND, source[15], b.comp(mod[0]), b.comp(mod[1]), mod[2])
		} else {
			t[2] = b.makeGate(AND, source[k+1], b.comp(mod[1]), mod[2])
		}
		if k > 11 {
			t[3] = b.makeGate(AND, source[15], b.comp(mod[0]), mod[1], mod[2])
		} else {
			t[3] = b.makeGate(AND, source[k+4], mod[1], mod[2])
		}
		shift[k] = b.makeGate(OR, t[:]...)
	}

//line gbgates/gbgates.gw:972
	shift[16] = b.makeGate(OR,
		b.makeGate(AND, b.comp(mod[2]), source[15]),
		b.makeGate(AND, b.comp(mod[2]), mod[1],
			b.makeGate(OR, source[14], source[13], source[12])),
		b.makeGate(AND, mod[2], b.comp(mod[1]), source[0]),
		b.makeGate(AND, mod[2], mod[1], source[3])) // ``carry''
	shift[17] = b.makeGate(OR,
		b.makeGate(AND, b.comp(mod[2]), b.comp(mod[1]),
			b.makeXor(source[15], source[14])),
		b.makeGate(AND, b.comp(mod[2]), mod[1],
			b.makeGate(OR, source[15], source[14], source[13], source[12], source[11]),
			b.makeGate(OR, b.comp(source[15]), b.comp(source[14]), b.comp(source[13]),
				b.comp(source[12]), b.comp(source[11]))),
		b.makeGate(AND, mod[2], mod[1],
			b.makeGate(OR, source[0], source[1], source[2]))) // ``overflow''

//line gbgates/gbgates.gw:935
	b.makeAdder(16, oldDest[:], source[:], sum[:], b.makeGate(AND, carry, mod[0]), true)   // adder
	b.makeAdder(16, oldDest[:], source[:], diff[:], b.makeGate(AND, carry, mod[0]), false) // subtracter
	sum[17] = b.makeGate(OR,
		b.makeGate(AND, oldDest[15], source[15], b.comp(sum[15])),
		b.makeGate(AND, b.comp(oldDest[15]), b.comp(source[15]), sum[15])) // overflow
	diff[17] = b.makeGate(OR,
		b.makeGate(AND, oldDest[15], b.comp(source[15]), b.comp(diff[15])),
		b.makeGate(AND, b.comp(oldDest[15]), source[15], diff[15])) // overflow

//line gbgates/gbgates.gw:692
	b.prefix, b.count = "Z", 0

//line gbgates/gbgates.gw:701
	nextLoc[0], nextNextLoc[0] = b.comp(&reg[0][0]), &reg[0][0]
	nextLoc[1], nextNextLoc[1] = b.makeXor(&reg[0][1], &reg[0][0]), b.comp(&reg[0][1])
	t5 := &reg[0][1]
	for k := 2; k < 16; k++ {
		nextLoc[k] = b.makeXor(&reg[0][k], b.makeGate(AND, &reg[0][0], t5))
		nextNextLoc[k] = b.makeXor(&reg[0][k], t5)
		t5 = b.makeGate(AND, t5, &reg[0][k])
	}

//line gbgates/gbgates.gw:711
	jump = b.makeGate(AND, op, mod[0], mod[1], mod[2], mod[3]) // assume |cond==0|
	for k := range 16 {
		result[k] = b.makeGate(OR,
			b.makeGate(AND, b.comp(op), log[k]),
			b.makeGate(AND, jump, nextLoc[k]),
			b.makeGate(AND, op, b.comp(mod[3]), shift[k]),
			b.makeGate(AND, op, mod[3], b.comp(mod[2]), b.comp(mod[1]), sum[k]),
			b.makeGate(AND, op, mod[3], b.comp(mod[2]), mod[1], diff[k]))
		result[k] = b.makeGate(OR,
			b.makeGate(AND, cond, change, source[k]),
			b.makeGate(AND, b.comp(cond), result[k]))
	}
	for k := 16; k < 18; k++ { // carry and overflow bits of the result
		result[k] = b.makeGate(OR,
			b.makeGate(AND, op, b.comp(mod[3]), shift[k]),
			b.makeGate(AND, op, mod[3], b.comp(mod[2]), b.comp(mod[1]), sum[k]),
			b.makeGate(AND, op, mod[3], b.comp(mod[2]), mod[1], diff[k]))
	}

//line gbgates/gbgates.gw:761
	t5 = b.makeGate(AND, change, b.comp(ind)) // should destination register change?
	for r := int64(1); r < regs; r++ {
		t4 := b.makeGate(AND, t5, destMatch[r]) // should register |r| change?
		for k := range 16 {
			t3 := b.makeGate(OR, b.makeGate(AND, t4, result[k]),
				b.makeGate(AND, b.comp(t4), &reg[r][k]))
			latchit(t3, &reg[r][k])
		}
	}

//line gbgates/gbgates.gw:772
	latchit(b.makeGate(OR,
		b.makeGate(AND, sign, cond),
		b.makeGate(AND, sign, jump),
		b.makeGate(AND, sign, ind),
		b.makeGate(AND, result[15], b.comp(cond), b.comp(jump), b.comp(ind))), sign)

//line gbgates/gbgates.gw:792
	t5 = b.makeGate(OR,
		b.makeGate(OR, result[0], result[1], result[2], result[3]),
		b.makeGate(OR, result[4], result[5], result[6], result[7]),
		b.makeGate(OR, result[8], result[9], result[10], result[11]),
		b.makeGate(OR, result[12], result[13], result[14],
			b.makeGate(AND, b.makeGate(OR, nonzero, sign), op, mod[0], b.comp(mod[2]), mod[3])))
	latchit(b.makeGate(OR,
		b.makeGate(AND, nonzero, cond),
		b.makeGate(AND, nonzero, jump),
		b.makeGate(AND, nonzero, ind),
		b.makeGate(AND, t5, b.comp(cond), b.comp(jump), b.comp(ind))), nonzero)

//line gbgates/gbgates.gw:778
	latchit(b.makeGate(OR,
		b.makeGate(AND, overflow, cond),
		b.makeGate(AND, overflow, jump),
		b.makeGate(AND, overflow, b.comp(op)),
		b.makeGate(AND, overflow, ind),
		b.makeGate(AND, result[17], b.comp(cond), b.comp(jump), b.comp(ind), op)), overflow)
	latchit(b.makeGate(OR,
		b.makeGate(AND, carry, cond),
		b.makeGate(AND, carry, jump),
		b.makeGate(AND, carry, b.comp(op)),
		b.makeGate(AND, carry, ind),
		b.makeGate(AND, result[16], b.comp(cond), b.comp(jump), b.comp(ind), op)), carry)

//line gbgates/gbgates.gw:741
	for k := range prog {
		latchit(mem[k+6], &prog[k])
	}
	nextra = b.makeGate(OR, b.makeGate(AND, ind, b.comp(cond)), b.makeGate(AND, ind, change))
	latchit(nextra, extra)
	nzs = b.makeGate(OR, mem[0], mem[1], mem[2], mem[3])
	nzd = b.makeGate(OR, dest[0], dest[1], dest[2], dest[3])

//line gbgates/gbgates.gw:815
	skip = b.makeGate(AND, cond, b.comp(change)) // false conditional?
	hop = b.makeGate(AND, b.comp(cond), jump)    // \.{JUMP} command?
	normal = b.makeGate(OR,
		b.makeGate(AND, skip, b.comp(ind)),
		b.makeGate(AND, skip, nzs),
		b.makeGate(AND, b.comp(skip), ind, b.comp(nzs)),
		b.makeGate(AND, b.comp(skip), b.comp(hop), nzd))
	special = b.makeGate(AND, b.comp(skip), ind, nzs)
	for k := range 16 {
		t5 = b.makeGate(OR,
			b.makeGate(AND, normal, nextLoc[k]),
			b.makeGate(AND, skip, ind, b.comp(nzs), nextNextLoc[k]),
			b.makeGate(AND, hop, b.comp(ind), source[k]),
			b.makeGate(AND, b.comp(skip), b.comp(hop), b.comp(ind), b.comp(nzd), result[k]))
		latchit(b.makeGate(OR,
			b.makeGate(AND, special, &reg[0][k]),
			b.makeGate(AND, b.comp(special), t5)), &reg[0][k])
		t4 := b.makeGate(OR,
			b.makeGate(AND, special, oldSrc[k]),
			b.makeGate(AND, b.comp(special), t5))
		b.newOutput(AND, t4, runBit) // memory address bit
	} // arcs for output bits will appear in big-endian order

//line gbgates/gbgates.gw:514
	if b.nextVert != b.N {
		return nil, gbgraph.Impossible // oops, we miscounted; this should be impossible
	}

//line gbgates/gbgates.gw:230
	return b.Graph, nil
}

//line gbgates/gbgates.gw:1011
func RunRisc(g *gbgraph.Graph, // graph output by |Risc|
	rom []int64, // contents of read-only memory
	traceRegs int64, // if nonzero, this many registers will be traced
	out io.Writer) (riscState [18]int64, code int64) {
	statusBits := [5]int{31, 27, 28, 29, 30} // |extra|, |sign|, |nonzero|, |carry|, |overflow|
	if traceRegs != 0 {

//line gbgates/gbgates.gw:1048
		for r := range traceRegs {
			fmt.Fprintf(out, " r%-2d ", r) // register names
		}
		fmt.Fprintf(out, " P XSNKV MEM\n") // |prog|, |extra|, status bits, memory

//line gbgates/gbgates.gw:1018
	}
	if _, code = GateEval(g, "0"); code < 0 { // reset the RISC by turning off the \.{RUN} bit
		return riscState, code // not a valid gate graph!
	}
	g.Vertices[0].X.I = 1 // turn the \.{RUN} bit on
	var l int64           // memory address
	for {
		l = 0
		for a := g.ZZ.A; a != nil; a = a.Next {
			l = 2*l + a.Tip.X.I // set $l=\null$memory address
		}
		if traceRegs != 0 {

//line gbgates/gbgates.gw:1060
			for r := range traceRegs {

//line gbgates/gbgates.gw:1079
				m := int64(0)
				for k := 16*r + 47; k > 16*r+31; k-- { // begin with the most significant bit
					if v := &g.Vertices[k]; v.Y.I == 'L' {
						m = 2*m + v.Z.V.X.I
					}
				}

//line gbgates/gbgates.gw:1062
				fmt.Fprintf(out, "%04x ", m)
			}

//line gbgates/gbgates.gw:1087
			m := int64(0)
			for k := 26; k > 16; k-- {
				m = 2*m + g.Vertices[k].Z.V.X.I // |prog|
			}

//line gbgates/gbgates.gw:1065
			status := []byte(".....")
			for i, k := range statusBits {
				if g.Vertices[k].Z.V.X.I != 0 {
					status[i] = "XSNKV"[i]
				}
			}
			fmt.Fprintf(out, "%03x%s ", m<<2, status)
			if l >= int64(len(rom)) {
				fmt.Fprintf(out, "????\n")
			} else {
				fmt.Fprintf(out, "%04x\n", rom[l])
			}

//line gbgates/gbgates.gw:1031
		}
		if l >= int64(len(rom)) {
			break // stop if memory check occurs
		}
		for k := range 16 {
			g.Vertices[k+1].X.I = rom[l] >> k & 1 // store bits of memory word in the input gates
		}
		GateEval(g, "") // do another RISC cycle
	}
	if traceRegs != 0 {

//line gbgates/gbgates.gw:1054
		fmt.Fprintf(out, "Execution terminated with memory address %04x.\n", l)

//line gbgates/gbgates.gw:1042
	}

//line gbgates/gbgates.gw:1093
	for r := range int64(16) {

//line gbgates/gbgates.gw:1079
		m := int64(0)
		for k := 16*r + 47; k > 16*r+31; k-- { // begin with the most significant bit
			if v := &g.Vertices[k]; v.Y.I == 'L' {
				m = 2*m + v.Z.V.X.I
			}
		}

//line gbgates/gbgates.gw:1095
		riscState[r] = m
	}

//line gbgates/gbgates.gw:1087
	m := int64(0)
	for k := 26; k > 16; k-- {
		m = 2*m + g.Vertices[k].Z.V.X.I // |prog|
	}

//line gbgates/gbgates.gw:1098
	m *= 2
	for _, k := range statusBits {
		m = 2*m + g.Vertices[k].Z.V.X.I
	}
	riscState[16] = m // program register and status bits go here
	riscState[17] = l // this is the out-of-range address that caused termination

//line gbgates/gbgates.gw:1044
	return riscState, 0
}

//line gbgates/gbgates.gw:1525
func Prod(m, n int64) (*gbgraph.Graph, error) { // lengths of the binary numbers to be multiplied
	if m < 2 {
		m = 2
	}
	if n < 2 {
		n = 2
	}

//line gbgates/gbgates.gw:1559
	mPlusN := m + n // guess what this variable holds

//line gbgates/gbgates.gw:1566
	f := int64(4)                                     // initially $\flog(m+n)$, later flog of other things
	for j, k := int64(3), int64(5); k < mPlusN; f++ { // $j=F_f$, $k=F_{f+1}$
		j, k = k, k+j
	}

//line gbgates/gbgates.gw:1561
	b := &builder{Graph: gbgraph.NewGraph((6*m - 7 + 3*f) * mPlusN)} // to be reduced eventually
	b.ID = fmt.Sprintf("prod(%d,%d)", m, n)
	b.UtilTypes = "ZZZIIVZZZZZZZA"

//line gbgates/gbgates.gw:1533

//line gbgates/gbgates.gw:1618
	b.prefix, b.count = "X", 0
	x := b.newVerts(m, 'I')
	b.prefix, b.count = "Y", 0
	y := b.newVerts(n, 'I')

//line gbgates/gbgates.gw:1630
	for j := range m {
		b.prefix, b.count = fmt.Sprintf("A%d:", j), 0
		b.newVerts(j, 'C') // these gates are the constant 0
		for k := range n {
			b.makeGate(AND, &x[j], &y[k])
		}
		b.newVerts(m-j, 'C') // these gates are the constant 0
	}

//line gbgates/gbgates.gw:1643
	aPos := func(j int64) int64 { // location of the least-significant bit of $A_j$
		if j < m {
			return (j + 1) * mPlusN
		}
		return (m + 5*((j-m)>>1) + 3 + ((j-m)&1)<<1) * mPlusN
	}
	for j := int64(0); j <= m-3; j++ {
		alpha, beta := b.Vertices[aPos(3*j):], b.Vertices[aPos(3*j+1):]
		b.prefix, b.count = fmt.Sprintf("P%d:", j), 0
		for k := range mPlusN {
			b.makeGate(XOR, &alpha[k], &beta[k])
		}
		b.prefix, b.count = fmt.Sprintf("Q%d:", j), 0
		for k := range mPlusN {
			b.makeGate(AND, &alpha[k], &beta[k])
		}

//line gbgates/gbgates.gw:1663
		alpha, beta = b.Vertices[b.nextVert-2*mPlusN:], b.Vertices[aPos(3*j+2):]
		b.prefix, b.count = fmt.Sprintf("A%d:", m+2*j), 0
		for k := range mPlusN {
			b.makeGate(XOR, &alpha[k], &beta[k])
		}
		b.prefix, b.count = fmt.Sprintf("R%d:", j), 0
		for k := range mPlusN {
			b.makeGate(AND, &alpha[k], &beta[k])
		}
		alpha, beta = b.Vertices[b.nextVert-3*mPlusN:], b.Vertices[b.nextVert-mPlusN:]
		b.prefix, b.count = fmt.Sprintf("A%d:", m+2*j+1), 0
		b.newVert('C') // another 0, it multiplies $Q\lor R$ by 2
		for k := range mPlusN - 1 {
			b.makeGate(OR, &alpha[k], &beta[k])
		}

//line gbgates/gbgates.gw:1660
	}

//line gbgates/gbgates.gw:1684
	alpha, beta := b.Vertices[aPos(3*m-6):], b.Vertices[aPos(3*m-5):]
	b.prefix, b.count = "U", 0
	for k := range mPlusN {
		b.makeGate(XOR, &alpha[k], &beta[k])
	}
	b.prefix, b.count = "V", 0
	for k := range mPlusN {
		b.makeGate(AND, &alpha[k], &beta[k])
	}

//line gbgates/gbgates.gw:1771
	w := make([]*gbgraph.Vertex, mPlusN)       // table of pointers to $w_k$
	c := make([]*gbgraph.Vertex, (f-1)*mPlusN) // table of pointers to potentially important $c_k^{\,i}$
	flog := make([]int64, mPlusN+1)            // table of flog values
	down := make([]int64, mPlusN+1)            // table of down values
	flog[1], flog[2] = 0, 2
	down[1], down[2] = 0, 1
	for i, j, k, l := int64(3), int64(2), int64(3), int64(3); l <= mPlusN; l++ {
		if l > k {
			i, j, k = i+1, k, k+j // $F_i=j<l\le k=F_{i+1}$
		}
		flog[l], down[l] = i, l-k+j
	}

//line gbgates/gbgates.gw:1785
	uu := b.Vertices[b.nextVert-2*mPlusN:] // $u_0$, $u_1$, \dots
	vv := b.Vertices[b.nextVert-mPlusN:]   // $v_0$, $v_1$, \dots
	b.prefix, b.count = "W", 0
	w[0] = b.newVert('C') // $w_0=0$
	w[1] = b.newVert('=')
	w[1].Z.V = &vv[0] // $w_1=v_0$
	var anc []int64   // table of ancestors of the current $k$
	for k := int64(2); k < mPlusN; k++ {

//line gbgates/gbgates.gw:1815
		anc = anc[:0]
		for j := k; j >= 2; j = down[j] {
			anc = append(anc, j) // the last of these will be 2
		}

//line gbgates/gbgates.gw:1823
		specGate := func(a byte, j, t int64, u, v *gbgraph.Vertex) *gbgraph.Vertex {
			prefix, count := b.prefix, b.count
			b.prefix, b.count = fmt.Sprintf("%c%d:%d", a, k, j), -1
			g := b.makeGate(t, u, v)
			b.prefix, b.count = prefix, count
			return g
		}

//line gbgates/gbgates.gw:1794
		i, cc, dd := int64(1), &vv[k-1], &uu[k-1] // |cc| and |dd| point to $c_k^{\,i}$ and $d_k^{\,i}$
		for l := len(anc) - 1; ; l-- {
			j := anc[l] // now $i=\down[j]$

//line gbgates/gbgates.gw:1832
			f = flog[j-i] // get ready to compute the second argument, $c_{k-i}^{\,j-i}$
			arg := &vv[k-i-1]
			if f > 0 {
				arg = c[k-i+(f-2)*mPlusN]
			}
			v := specGate('B', j, AND, dd, arg)

//line gbgates/gbgates.gw:1798

//line gbgates/gbgates.gw:1840
			if l > 0 {
				cc = specGate('C', j, OR, cc, v)
			} else {
				cc = b.makeGate(OR, cc, v) // if $l$ is zero, this gate is $c_k^k=w_k$
			}

//line gbgates/gbgates.gw:1799
			if flog[j] < flog[j+1] { // $j$ is a Fibonacci number
				c[k+(flog[j]-2)*mPlusN] = cc
			}
			if l == 0 {
				break
			}

//line gbgates/gbgates.gw:1849
			arg = &uu[k-i-1]
			if f > 0 {
				arg = &b.Vertices[b.Index(c[k-i+(f-2)*mPlusN])+1] // the gate after $c_{k-i}^{\,j-i}$
			}
			dd = specGate('D', j, AND, dd, arg)

//line gbgates/gbgates.gw:1806
			i = j
		}
		w[k] = cc
	}

//line gbgates/gbgates.gw:1860
	b.prefix, b.count = "Z", 0
	for k := range mPlusN {
		b.newOutput(XOR, &uu[k], w[k])
	}

//line gbgates/gbgates.gw:1759
	b.N = b.nextVert // reduce to the actual number of gates used

//line gbgates/gbgates.gw:1534
	return reduce(b.Graph), nil
}

//line gbgates/gbgates.gw:1910
func PartialGates(g *gbgraph.Graph, // generalized gate graph
	r int64, // the number of initial gates to leave untouched
	prob int64, // scaled probability of not touching subsequent input gates
	seed int64, // seed value for random number generation
	buf *strings.Builder) (*gbgraph.Graph, error) { // optional information about partial assignment
	if g == nil {
		return nil, gbgraph.MissingOperand // where is |g|?
	}
	rng := gbflip.New(seed) // get them random numbers rolling
	if buf == nil {
		buf = new(strings.Builder)
	}

//line gbgates/gbgates.gw:1929
scan:
	for k := max(r, 0); k < g.N; k++ {
		switch v := &g.Vertices[k]; v.Y.I {
		case 'C', '=': // input gates might still follow
		case 'I':
			if rng.Next()>>15 >= prob {
				v.Y.I, v.Z.I = 'C', rng.Next()>>30
				buf.WriteByte('0' + byte(v.Z.I))
			} else {
				buf.WriteByte('*')
			}
		default:
			break scan // no more input gates can follow
		}
	}

//line gbgates/gbgates.gw:1923
	g = reduce(g)

//line gbgates/gbgates.gw:1949
	if len(g.ID) > 54 {
		g.ID = g.ID[:51] + "..."
	}
	g.ID = fmt.Sprintf("partial_gates(%s,%d,%d,%d)", g.ID, r, prob, seed)

//line gbgates/gbgates.gw:1925
	return g, nil
}
