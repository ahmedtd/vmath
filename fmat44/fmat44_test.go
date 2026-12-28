package fmat44

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ahmedtd/vmath/fvec4"
)

func TestMulMV(t *testing.T) {
	testCases := []struct {
		A    T
		B    fvec4.T
		Want fvec4.T
	}{
		{
			A:    Identity(),
			B:    fvec4.T{1, 2, 3, 4},
			Want: fvec4.T{1, 2, 3, 4},
		},
		{
			A: T{
				2, 0, 0, 0,
				0, 2, 0, 0,
				0, 0, 2, 0,
				0, 0, 0, 2,
			},
			B:    fvec4.T{1, 2, 3, 4},
			Want: fvec4.T{2, 4, 6, 8},
		},
		{
			// A permutation matrix, so each output element depends on a
			// different single input element -- catches row/column mixups.
			A: T{
				0, 1, 0, 0,
				0, 0, 1, 0,
				0, 0, 0, 1,
				1, 0, 0, 0,
			},
			B:    fvec4.T{10, 20, 30, 40},
			Want: fvec4.T{20, 30, 40, 10},
		},
		{
			A: T{
				1, 2, 3, 4,
				5, 6, 7, 8,
				9, 10, 11, 12,
				13, 14, 15, 16,
			},
			B:    fvec4.T{1, 1, 1, 1},
			Want: fvec4.T{10, 26, 42, 58},
		},
	}
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%v*%v", tc.A, tc.B), func(t *testing.T) {
			got := MulMV(&tc.A, tc.B)
			if diff := cmp.Diff(got, tc.Want); diff != "" {
				t.Errorf("Bad result; diff (-got +want)\n%s", diff)
			}
		})
	}
}

func TestMulMV2(t *testing.T) {
	a := T{
		1, 2, 3, 4,
		5, 6, 7, 8,
		9, 10, 11, 12,
		13, 14, 15, 16,
	}
	b := fvec4.T{1, -2, 3, 1}
	c := fvec4.T{0.5, 4, -1, 0}

	gotB, gotC := MulMV2(&a, b, c)
	if diff := cmp.Diff(gotB, MulMV(&a, b)); diff != "" {
		t.Errorf("Bad a*b; diff (-got +want)\n%s", diff)
	}
	if diff := cmp.Diff(gotC, MulMV(&a, c)); diff != "" {
		t.Errorf("Bad a*c; diff (-got +want)\n%s", diff)
	}
}

// Checks MulMV and MulMV2 against a plain loop.  The inputs are small integers,
// so every product and sum is exact, whatever order they are added in.
func TestMulMVMatchesLoop(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	small := func() float32 { return float32(rng.IntN(201) - 100) }
	mul := func(a *T, v fvec4.T) fvec4.T {
		out := fvec4.T{}
		for r := range 4 {
			for c := range 4 {
				out[r] += a[4*r+c] * v[c]
			}
		}
		return out
	}
	for range 1000 {
		var a T
		var b, c fvec4.T
		for i := range a {
			a[i] = small()
		}
		for i := range b {
			b[i], c[i] = small(), small()
		}
		wantB, wantC := mul(&a, b), mul(&a, c)
		if got := MulMV(&a, b); got != wantB {
			t.Fatalf("MulMV(%v, %v) = %v, want %v", a, b, got, wantB)
		}
		if gotB, gotC := MulMV2(&a, b, c); gotB != wantB || gotC != wantC {
			t.Fatalf("MulMV2(%v, %v, %v) = %v, %v, want %v, %v", a, b, c, gotB, gotC, wantB, wantC)
		}
	}
}

var sinkB, sinkC fvec4.T

func BenchmarkMulMV(b *testing.B) {
	a, v := Identity(), fvec4.T{1, 2, 3, 4}
	for b.Loop() {
		sinkB = MulMV(&a, v)
	}
}

func BenchmarkMulMV2(b *testing.B) {
	a, v, w := Identity(), fvec4.T{1, 2, 3, 4}, fvec4.T{5, 6, 7, 8}
	for b.Loop() {
		sinkB, sinkC = MulMV2(&a, v, w)
	}
}
