package vec3

import (
	"math"
	"testing"
)

func TestNormalize(t *testing.T) {
	if got := Normalize(T{}); got != (T{}) {
		t.Errorf("Normalize(0) = %v, want 0", got)
	}
	got := Normalize(T{3, 0, 4})
	if want := (T{0.6, 0, 0.8}); math.Abs(got[0]-want[0]) > 1e-15 || got[1] != 0 || math.Abs(got[2]-want[2]) > 1e-15 {
		t.Errorf("Normalize(3, 0, 4) = %v, want %v", got, want)
	}
}
