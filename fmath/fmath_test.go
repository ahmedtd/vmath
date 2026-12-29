package fmath

import "testing"

func TestFunctions(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want float32
	}{
		{"Abs(-1.5)", Abs(-1.5), 1.5},
		{"Atan2(1, 0)", Atan2(1, 0), Pi / 2},
		{"Atan2(0, -1)", Atan2(0, -1), Pi},
		{"Ceil(-1.5)", Ceil(-1.5), -1},
		{"Cos(0)", Cos(0), 1},
		{"Floor(-1.5)", Floor(-1.5), -2},
		{"Sin(Pi/2)", Sin(Pi / 2), 1},
		{"Sqrt(2)", Sqrt(2), 1.41421356237},
	} {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}
