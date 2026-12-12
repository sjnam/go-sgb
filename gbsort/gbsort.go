//line gbsort.gw:12
package gbsort

import "github.com/sjnam/go-sgb/gbflip" // we need to use the random number generator

//line gbsort.gw:55
type Node[T any] struct {
	Key  int64    // a numeric quantity, assumed nonnegative
	Data T        // whatever else the application wants to have in a node
	Link *Node[T] // the next node on a list
}

//line gbsort.gw:94
func LinkSort[T any](l *Node[T], r *gbflip.RNG) [128]*Node[T] {

//line gbsort.gw:115
	randKey := func(*Node[T]) int { return int(r.Next() >> 23) }
	byteKey := func(shift uint) func(*Node[T]) int {
		return func(p *Node[T]) int { return int((p.Key >> shift) & 0xff) }
	}

//line gbsort.gw:96

//line gbsort.gw:168
	a := bucketize(l, randKey)

//line gbsort.gw:97

//line gbsort.gw:171
	b := rebucket(&a, false, randKey)

//line gbsort.gw:98

//line gbsort.gw:174
	a = rebucket(&b, false, byteKey(0)) // extract the eight least significant bits

//line gbsort.gw:99

//line gbsort.gw:181
	b = rebucket(&a, true, byteKey(8)) // extract the next eight bits

//line gbsort.gw:100

//line gbsort.gw:184
	a = rebucket(&b, false, byteKey(16)) // extract the next eight bits

//line gbsort.gw:101

//line gbsort.gw:192
	b = rebucket(&a, true, byteKey(24)) // extract the most significant bits

//line gbsort.gw:102
	return [128]*Node[T](b[:128])
}

//line gbsort.gw:125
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

//line gbsort.gw:141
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
