//line gbflip.gw:276
package gbflip

import "testing"

func TestFlip(t *testing.T) {
	r := New(-314159)
	if v := r.Next(); v != 119318998 {
		t.Fatalf("Failure on the first try! (%d)", v)
	}
	for range 133 {
		r.Next()
	}
	if v := r.Unif(0x55555555); v != 748103812 {
		t.Fatalf("Failure on the second try! (%d)", v)
	}
}

//line gbflip.gw:299
func TestIndependentStreams(t *testing.T) {
	r1, r2 := New(-314159), New(271828)
	want := New(-314159)
	for i := range 1000 {
		r2.Next()
		if v, w := r1.Next(), want.Next(); v != w {
			t.Fatalf("The streams disagree at step %d: %d != %d", i, v, w)
		}
	}
}

//line gbflip.gw:316
func TestUnifRejectionTrace(t *testing.T) {
	const m = int64(0x55555555)
	if thr := twoToThe31 - twoToThe31%m; thr != m {
		t.Fatalf("t = %d, want %d", thr, m)
	}
	r := New(-314159)
	r.Next()
	for range 133 {
		r.Next()
	}

//line gbflip.gw:330
	for _, want := range []int64{2081307921, 1621414801, 1469108743} {
		if v := r.Next(); v != want {
			t.Fatalf("The value to be rejected is %d, but got %d", want, v)
		}
	}
	if v := r.Next(); v != 748103812 {
		t.Fatalf("The value to be accepted is 748103812, but got %d", v)
	}

//line gbflip.gw:327
}
