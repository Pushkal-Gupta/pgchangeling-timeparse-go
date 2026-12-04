package timeparse

import (
	"math"
	"testing"
)

// The adapter writes floats with floatRepr, and the replay compares the numbers they
// denote, so a change to where repr() switches to an exponent passes every tape. These
// are Python 3.14's repr() of each value.
func TestFloatRepr(t *testing.T) {
	cases := []struct {
		f    float64
		want string
	}{
		{1e16, "1e+16"},
		{9999999999999998.0, "9999999999999998.0"},
		{1e-4, "0.0001"},
		{9.9e-05, "9.9e-05"},
		{1e-5, "1e-05"},
		{0.5, "0.5"},
		{123.0, "123.0"},
		{1e22, "1e+22"},
		{-1.5e-07, "-1.5e-07"},
		{5e-324, "5e-324"},
		{1.7976931348623157e308, "1.7976931348623157e+308"},
		{math.Copysign(0, -1), "-0.0"},
		{1234567890123456.7, "1234567890123456.8"},
		{0.0001234, "0.0001234"},
		{1e+100, "1e+100"},
		{-2.5e-10, "-2.5e-10"},
		{math.Inf(1), "inf"},
		{math.Inf(-1), "-inf"},
		{math.NaN(), "nan"},
	}
	for _, c := range cases {
		if got := floatRepr(c.f); got != c.want {
			t.Errorf("floatRepr(%v) = %q, want %q", c.f, got, c.want)
		}
	}
}
