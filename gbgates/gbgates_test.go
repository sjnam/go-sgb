//line gbgates/gbgates.gw:1958
package gbgates

import (
	"io"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/sjnam/go-sgb/gbflip"
	"github.com/sjnam/go-sgb/gbgraph"
)

//line gbgates/gbgates.gw:1975
func must(g *gbgraph.Graph, err error) *gbgraph.Graph {
	if err != nil {
		panic(err)
	}
	return g
}

//line gbgates/gbgates.gw:1986
func checkOrder(t *testing.T, g *gbgraph.Graph, maxArgs int) {
	stage := 0 // we should see inputs, then latches, then other gates
	for v := range g.AllVertices() {
		now := 2
		if v.Y.I == 'I' {
			now = 0
		} else if v.Y.I == 'L' {
			now = 1
		}
		args := 0
		for a := range v.AllArcs() {
			args++
			if g.Index(a.Tip) >= g.Index(v) {
				t.Errorf("%s: %s precedes its argument %s", g.ID, v.Name, a.Tip.Name)
			}
		}
		if now < stage || args > maxArgs || (v.Y.I == NOT) != (args == 1) ||
			v.Y.I == 'L' && g.Index(v.Z.V) <= g.Index(v) {
			t.Errorf("%s: gate %s is out of order", g.ID, v.Name)
		}
		stage = now
	}
}

//line gbgates/gbgates.gw:2027
type machine struct {
	reg        [16]int64
	regs       int64 // the number of registers supported
	s, n, k, v int64
}

func bit(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func signed(x int64) int64 { return int64(int16(x)) }

func (z *machine) step(mem func(int64) int64) {
	inst, next := mem(z.reg[0]), z.reg[0]+1
	dst, mod, op, src := inst>>12, inst>>8&15, inst>>6&3, inst&15
	imm := src&7 - src&8
	val := z.reg[src]
	load := true

//line gbgates/gbgates.gw:2072
	if op == 2 {
		load = mod>>(2*z.s+z.n)&1 != 0
	} else if op == 3 {
		load = mod>>(2*z.k+z.v)&1 != 0
	}

//line gbgates/gbgates.gw:2049
	switch inst >> 4 & 3 {
	case 0:
		val = imm & 0xffff
	case 1:
		val = (z.reg[dst] + imm) & 0xffff
	case 3:
		if src == 0 {
			val = next
			next++
		}
		val = mem(val & 0xffff)
	}

//line gbgates/gbgates.gw:2079
	res, jump, old := val, false, z.reg[dst]
	carried := false // should the previous \.S and \.N affect the new \.N?
	before := z.s | z.n
	if op == 0 {
		res = 0
		for k := range 16 {
			res |= mod >> (2*(old>>k&1) + val>>k&1) & 1 << k
		}
	} else if op == 1 && mod < 8 {

//line gbgates/gbgates.gw:2101
		sv := signed(val)
		switch mod {
		case 0, 1:
			res, z.k, z.v = val<<1|val>>15*(mod&1), val>>15, bit(signed(2*sv) != 2*sv)
		case 2, 3:
			res, z.k, z.v = val<<4|val>>12*(mod&1), bit(val>>12 != 0), bit(signed(16*sv) != 16*sv)
		case 4:
			res, z.k, z.v = sv>>1, val&1, 0
		case 5:
			res, z.k, z.v = val>>1, val&1, 0
		case 6:
			res, z.k, z.v = sv>>4, val>>3&1, bit(val&7 != 0)
		case 7:
			res, z.k, z.v = val>>4, val>>3&1, bit(val&7 != 0)
		}
		res &= 0xffff

//line gbgates/gbgates.gw:2089
	} else if op == 1 && mod < 12 {

//line gbgates/gbgates.gw:2119
		carried = mod&1 != 0
		c := z.k * (mod & 1)
		if mod < 10 {
			res = old + val + c
			z.v = bit(signed(res) != signed(old)+signed(val)+c)
		} else {
			res = old - val - c
			z.v = bit(signed(res) != signed(old)-signed(val)-c)
		}
		z.k = res >> 16 & 1
		res &= 0xffff

//line gbgates/gbgates.gw:2091
	} else if op == 1 && mod < 15 {
		res, z.k, z.v = 0, 0, 0
	} else if op == 1 {
		res, load, jump = next&0xffff, dst != 0, true
	}
	if op < 2 && !jump {
		z.s, z.n = res>>15, bit(res&0x7fff != 0 || carried && before != 0)
	}

//line gbgates/gbgates.gw:2062
	z.reg[0] = next & 0xffff
	if load && dst < z.regs {
		z.reg[dst] = res
	}
	if jump {
		z.reg[0] = val
	}
}

//line gbgates/gbgates.gw:2205
func binary(x, n int64) string { // the |n|-bit representation of |x|, little-endian
	s := make([]byte, n)
	for k := range s {
		s[k] = '0' + byte(x>>k&1)
	}
	return string(s)
}

func reversed(s string) string {
	b := []byte(s)
	slices.Reverse(b)
	return string(b)
}

//line gbgates/gbgates.gw:2339
func randomNetwork(seed int64, plain bool) *gbgraph.Graph {
	rng := gbflip.New(seed)
	inputs, latches := 1+rng.Unif(6), rng.Unif(5)
	g := gbgraph.NewGraph(inputs + latches + 1 + rng.Unif(20))
	for k := range g.N {
		v := &g.Vertices[k]
		v.Name = "g" + strconv.FormatInt(k, 10)

//line gbgates/gbgates.gw:2361
		v.Y.I = int64("&|^~C="[rng.Unif(6)])
		if k < inputs {
			v.Y.I = int64("IIIC"[rng.Unif(4)])
		} else if k < inputs+latches {
			v.Y.I = 'L'
		}
		args := 1 + rng.Unif(4)
		switch v.Y.I {
		case 'I', 'L', 'C':
			args = 0
		case NOT, '=':
			args = 1
		}
		for range args {
			g.NewArc(v, &g.Vertices[rng.Unif(k)], delay)
		}
		if v.Y.I == 'C' {
			v.Z.I = rng.Unif(2)
			if plain {
				v.Y.I = int64("|&"[v.Z.I])
			}
		} else if v.Y.I == '=' && plain {
			v.Y.I = OR
		} else if v.Y.I == '=' {
			v.Z.V, v.Arcs = v.Arcs.Tip, nil
		}

//line gbgates/gbgates.gw:2347
	}
	for k := range latches {
		v := &g.Vertices[inputs+k]
		v.Z.V = &g.Vertices[inputs+k+rng.Unif(g.N-inputs-k)]
	}
	for range 1 + rng.Unif(5) {
		a := g.VirginArc()
		a.Tip = &g.Vertices[rng.Unif(g.N)]
		a.Next, g.ZZ.A = g.ZZ.A, a
	}
	return g
}

//line gbgates/gbgates.gw:2011
func TestRiscSize(t *testing.T) {
	for regs := int64(2); regs <= 16; regs++ {
		g := must(Risc(regs))
		if g.N != 1400+115*regs {
			t.Errorf("%s has %d gates", g.ID, g.N)
		}
		checkOrder(t, g, max(5, int(regs)))
	}
	if g := must(Risc(17)); g.ID != "risc(16)" {
		t.Errorf("Risc(17) gives %s", g.ID)
	}
}

//line gbgates/gbgates.gw:2134
func TestRiscInstructions(t *testing.T) {
	for _, regs := range []int64{2, 8, 16} {
		g := must(Risc(regs))
		GateEval(g, "0")
		g.Vertices[0].X.I = 1
		z := machine{regs: regs}
		rng := gbflip.New(regs)
		rom := make([]int64, 1<<16)
		for k := range rom {
			rom[k] = rng.Unif(1 << 16)
		}
		for k := range 20000 {
			inst := rom[z.reg[0]]
			z.step(func(l int64) int64 { return rom[l] })

//line gbgates/gbgates.gw:2155
			for done := false; !done; {
				var l int64
				for a := g.ZZ.A; a != nil; a = a.Next {
					l = 2*l + a.Tip.X.I
				}
				for k := range 16 {
					g.Vertices[k+1].X.I = rom[l] >> k & 1
				}
				GateEval(g, "")
				done = g.Vertices[31].Z.V.X.I == 0 // no |extra| cycle is needed
			}

//line gbgates/gbgates.gw:2149

//line gbgates/gbgates.gw:2168
			bits := func(k, n int) (m int64) { // |n| bits that are about to be latched
				for ; n > 0; n-- {
					m = 2*m + g.Vertices[k+n-1].Z.V.X.I
				}
				return
			}
			for r := range regs {
				if bits(int(16*r+32), 16) != z.reg[r] {
					t.Fatalf("%s: step %d, instruction %04x: r%d is %04x, not %04x",
						g.ID, k, inst, r, bits(int(16*r+32), 16), z.reg[r])
				}
			}
			if bits(27, 4) != z.s+2*z.n+4*z.k+8*z.v {
				t.Fatalf("%s: step %d, instruction %04x: status is %x", g.ID, k, inst, bits(27, 4))
			}

//line gbgates/gbgates.gw:2150
		}
	}
}

//line gbgates/gbgates.gw:2187
func TestRunRisc(t *testing.T) {
	g := must(Risc(4))
	var out strings.Builder
	st, code := RunRisc(g, []int64{0x2ff0, 0x1234, 0x3a22, 0x0f8f}, 4, &out)
	if code != 0 || st[2] != 0x1234 || st[3] != 0x1234 || st[17] != 0xffff {
		t.Errorf("the final state is %x", st)
	}
	if s := out.String(); !strings.HasSuffix(s, "Execution terminated with memory address ffff.\n") {
		t.Errorf("the trace is %s", s)
	}
	if _, code := RunRisc(nil, nil, 0, io.Discard); code >= 0 {
		t.Errorf("RunRisc(nil) gives %d", code)
	}
}

//line gbgates/gbgates.gw:2220
func TestProd(t *testing.T) {
	for m := int64(2); m <= 6; m++ {
		for n := int64(2); n <= 6; n++ {
			g := must(Prod(m, n))
			checkOrder(t, g, 2)
			for x := range int64(1) << m {
				for y := range int64(1) << n {
					z, code := GateEval(g, binary(x, m)+binary(y, n))
					if code != 0 || z != reversed(binary(x*y, m+n)) {
						t.Errorf("%s: %dx%d=%s", g.ID, x, y, z)
					}
				}
			}
		}
	}
}

//line gbgates/gbgates.gw:2240
func TestPartialProd(t *testing.T) {
	for seed := range int64(300) {
		m, n := 2+seed%5, 2+seed%4
		var buf strings.Builder
		g := must(PartialGates(must(Prod(m, n)), 0, 30000, seed, &buf))
		for k := range int64(64) {
			x := []byte(binary(k*(seed+1234567)>>3, m+n))
			for i, c := range []byte(buf.String()) {
				if c != '*' {
					x[i] = c
				}
			}

//line gbgates/gbgates.gw:2271
			for v := range g.AllVertices() {
				if v.Y.I == 'I' {
					i, _ := strconv.Atoi(v.Name[1:])
					if v.Name[0] == 'Y' {
						i += int(m)
					}
					v.X.I = int64(x[i] - '0')
				}
			}
			z, code := GateEval(g, "")

//line gbgates/gbgates.gw:2253
			var a, b int64
			for i, c := range x {
				if i < int(m) {
					a += int64(c-'0') << i
				} else {
					b += int64(c-'0') << (i - int(m))
				}
			}
			if code != 0 || z != reversed(binary(a*b, m+n)) {
				t.Errorf("%s: %dx%d=%s", g.ID, a, b, z)
			}
		}
	}
}

//line gbgates/gbgates.gw:2288
func TestReduce(t *testing.T) {
	for seed := range int64(3000) {
		rng := gbflip.New(seed)
		g := randomNetwork(seed, true)
		h := must(PartialGates(randomNetwork(seed, false), g.N, 0, 0, nil))
		for range 20 {

//line gbgates/gbgates.gw:2321
			for v := range g.AllVertices() {
				if v.Y.I == 'I' {
					v.X.I = rng.Unif(2)
				}
			}

//line gbgates/gbgates.gw:2295
			GateEval(g, "")
		}
		twin := map[string]*gbgraph.Vertex{}
		for v := range g.AllVertices() {
			twin[v.Name] = v
		}
		for v := range h.AllVertices() {
			if v.Y.I == 'L' {
				v.Z.V.X.I = twin[v.Name].Z.V.X.I
			}
			if v.Y.I == 'C' || v.Y.I == '=' {
				t.Errorf("seed %d: gate %s has type %c", seed, v.Name, v.Y.I)
			}
		}
		for range 20 {

//line gbgates/gbgates.gw:2321
			for v := range g.AllVertices() {
				if v.Y.I == 'I' {
					v.X.I = rng.Unif(2)
				}
			}

//line gbgates/gbgates.gw:2311
			want, _ := GateEval(g, "")

//line gbgates/gbgates.gw:2328
			for v := range h.AllVertices() {
				if v.Y.I == 'I' {
					v.X.I = twin[v.Name].X.I
				}
			}

//line gbgates/gbgates.gw:2313
			if have, code := GateEval(h, ""); code != 0 || have != want {
				t.Fatalf("seed %d: outputs are %s, not %s", seed, have, want)
			}
		}
	}
}

//line gbgates/gbgates.gw:2393
func TestSample(t *testing.T) {
	var buf strings.Builder
	g := must(PartialGates(must(Risc(0)), 1, 43210, 98765, &buf))
	if g.ID != "partial_gates(risc(16),1,43210,98765)" || g.N != 1702 || g.M != 3796 {
		t.Errorf("%s has %d vertices and %d arcs", g.ID, g.N, g.M)
	}
	if v := &g.Vertices[79]; v.Name != "R10:10" || v.Y.I != 'L' {
		t.Errorf("vertex 79 is %s, of type %c", v.Name, v.Y.I)
	}
	if buf.Len() != 16 {
		t.Errorf("the partial assignment is %s", buf.String())
	}
}
