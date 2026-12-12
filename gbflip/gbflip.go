//line gbflip.gw:30
package gbflip

//line gbflip.gw:88
type RNG struct {
	a    [56]int64 // pseudo-random values; |a[0]| is the sentinel $-1$
	fptr int       // position of the next |a| value to be exported
}

//line gbflip.gw:110
func (r *RNG) Next() int64 {
	if v := r.a[r.fptr]; v >= 0 {
		r.fptr--
		return v
	}
	return r.cycle()
}

//line gbflip.gw:141
func modDiff(x, y int64) int64 { return (x - y) & 0x7fffffff } // difference modulo $2^{31}$

func (r *RNG) cycle() int64 {
	i := 1
	for j := 32; j <= 55; i, j = i+1, j+1 {
		r.a[i] = modDiff(r.a[i], r.a[j])
	}
	for j := 1; i <= 55; i, j = i+1, j+1 {
		r.a[i] = modDiff(r.a[i], r.a[j])
	}
	r.fptr = 54
	return r.a[55]
}

//line gbflip.gw:169
func New(seed int64) *RNG {
	r := new(RNG)
	r.a[0] = -1 // the sentinel
	prev, next := seed, int64(1)
	seed = modDiff(prev, 0) // strip off the sign
	prev = seed
	r.a[55] = prev
	for i := 21; i != 0; i = (i + 21) % 55 {
		r.a[i] = next

//line gbflip.gw:198
		next = modDiff(prev, next)
		if seed&1 != 0 {
			seed = 0x40000000 + (seed >> 1)
		} else {
			seed >>= 1 // cyclic shift right 1
		}
		next = modDiff(next, seed)

//line gbflip.gw:179
		prev = r.a[i]
	}

//line gbflip.gw:237
	for range 5 {
		r.cycle()
	}

//line gbflip.gw:182
	return r
}

//line gbflip.gw:260
const twoToThe31 = int64(1) << 31

func (r *RNG) Unif(m int64) int64 {
	t := twoToThe31 - twoToThe31%m
	x := r.Next()
	for x >= t {
		x = r.Next()
	}
	return x % m
}
