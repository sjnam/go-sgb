//line gbsort.gw:11
package gbsort

import "github.com/sjnam/go-sgb/gbflip" // we need to use the random number generator

//line gbsort.gw:54
type Node[T any] struct {
	Key  int64    // a numeric quantity, assumed nonnegative
	Data T        // whatever else the application wants to have in a node
	Link *Node[T] // the next node on a list
}

//line gbsort.gw:93
func LinkSort[T any](l *Node[T], r *gbflip.RNG) [128]*Node[T] {

//line gbsort.gw:114
	randKey := func(*Node[T]) int { return int(r.Next() >> 23) }
	byteKey := func(shift uint) func(*Node[T]) int {
		return func(p *Node[T]) int { return int((p.Key >> shift) & 0xff) }
	}

//line gbsort.gw:95

//line gbsort.gw:167
	a := bucketize(l, randKey)

//line gbsort.gw:96

//line gbsort.gw:170
	b := rebucket(&a, false, randKey)

//line gbsort.gw:97

//line gbsort.gw:173
	a = rebucket(&b, false, byteKey(0)) // extract the eight least significant bits

//line gbsort.gw:98

//line gbsort.gw:180
	b = rebucket(&a, true, byteKey(8)) // extract the next eight bits

//line gbsort.gw:99

//line gbsort.gw:183
	a = rebucket(&b, false, byteKey(16)) // extract the next eight bits

//line gbsort.gw:100

//line gbsort.gw:191
	b = rebucket(&a, true, byteKey(24)) // extract the most significant bits

//line gbsort.gw:101
	return [128]*Node[T](b[:128])
}

//line gbsort.gw:124
func bucketize[T any](l *Node[T], keyOf func(*Node[T]) int) (b [256]*Node[T]) {
	for p := l; p != nil; {
		k := keyOf(p)
		q := p.Link
		p.Link = b[k]
		b[k] = p
		p = q
	}
	return
}

//line gbsort.gw:140
func rebucket[T any](
	src *[256]*Node[T],
	forward bool,
	keyOf func(*Node[T]) int,
) (b [256]*Node[T]) {
	spread := func(p *Node[T]) {
		for p != nil {
			k := keyOf(p)
			q := p.Link
			p.Link = b[k]
			b[k] = p
			p = q
		}
	}
	if forward {
		for i := range 256 {
			spread(src[i])
		}
	} else {
		for i := 255; i >= 0; i-- {
			spread(src[i])
		}
	}
	return
}
