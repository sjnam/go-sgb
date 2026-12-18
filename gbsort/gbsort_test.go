//line gbsort.gw:201
package gbsort

import (
	"testing"

	"github.com/sjnam/go-sgb/gbflip"
)

func collect[T any](s [128]*Node[T]) []*Node[T] {
	var out []*Node[T]
	for j := 127; j >= 0; j-- {
		for p := s[j]; p != nil; p = p.Link {
			out = append(out, p)
		}
	}
	return out
}

//line gbsort.gw:220
func TestLinkSortOrder(t *testing.T) {
	r := gbflip.New(-314159)
	const n = 1000
	var head *Node[int]
	for i := range n {
		head = &Node[int]{Key: r.Unif(1 << 30), Data: i, Link: head}
	}
	out := collect(LinkSort(head, r))
	if len(out) != n {
		t.Fatalf("%d nodes came out, not %d", len(out), n)
	}
	for i := 1; i < len(out); i++ {
		if out[i-1].Key < out[i].Key {
			t.Fatalf("Out of order at position %d: %d < %d",
				i, out[i-1].Key, out[i].Key)
		}
	}
}

//line gbsort.gw:244
func TestLinkSortBuckets(t *testing.T) {
	r := gbflip.New(271828)
	const n = 500
	seen := map[int]bool{}
	var head *Node[int]
	for i := range n {
		head = &Node[int]{Key: r.Unif(1 << 31), Data: i, Link: head}
	}
	s := LinkSort(head, r)
	count := 0
	for j := 127; j >= 0; j-- {
		for p := s[j]; p != nil; p = p.Link {
			if got := int(p.Key >> 24); got != j {
				t.Fatalf("Key %d is in list %d, not %d", p.Key, j, got)
			}
			seen[p.Data] = true
			count++
		}
	}
	if count != n || len(seen) != n {
		t.Fatalf("Nodes were not preserved: count=%d, distinct=%d", count, len(seen))
	}
}

//line gbsort.gw:273
func shuffleOrder(seed int64) []int {
	r := gbflip.New(seed)
	var head *Node[int]
	for i := range 50 {
		head = &Node[int]{Key: 7, Data: i, Link: head} // all weights are equal
	}
	var order []int
	for _, p := range collect(LinkSort(head, r)) {
		order = append(order, p.Data)
	}
	return order
}

func TestLinkSortRandomTies(t *testing.T) {
	a := shuffleOrder(42)
	if !slicesEqual(a, shuffleOrder(42)) {
		t.Fatal("The same seed gave two different orders")
	}
	if slicesEqual(a, shuffleOrder(43)) {
		t.Fatal("Different seeds gave the same order")
	}
}

//line gbsort.gw:297
func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
