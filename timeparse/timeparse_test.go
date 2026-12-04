package timeparse

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestDocstringExamples(t *testing.T) {
	cases := []struct {
		in, gran, want string
	}{
		{"1:24", "seconds", "84"},
		{":22", "seconds", "22"},
		{"1 minute, 24 secs", "seconds", "84"},
		{"1m24s", "seconds", "84"},
		{"1.2 minutes", "seconds", "72"},
		{"1.2 seconds", "seconds", "1.2"},
		{"- 1 minute", "seconds", "-60"},
		{"+ 1 minute", "seconds", "60"},
		{"1:30", "seconds", "90"},
		{"1:30", "minutes", "5400"},
		{"1-04:18:35.25", "seconds", "101915.25"},
		{"-0.0 s", "seconds", "-0.0"},
		{"1.0s", "seconds", "1.0"},
		{"4.1m", "seconds", "246"},
		{"1e5s", "seconds", "None"},
		{"   ", "seconds", "None"},
		{"\u0661\u0662 m", "seconds", "720"},
		{"3 \u212ays", "seconds", "None"}, // "kys" is no unit, whatever the case
		{"3 wee\u212as", "seconds", "1814400"},
		{"2 m\u0131n", "seconds", "120"},
		{"1." + strings.Repeat("0", 40) + "1 m", "seconds", "60"},
	}
	for _, c := range cases {
		r, err := Timeparse(c.in, c.gran)
		got := "None"
		if r != nil {
			got = r.String()
		}
		if err != nil || got != c.want {
			t.Errorf("Timeparse(%q, %q) = %s, %v; want %s", c.in, c.gran, got, err, c.want)
		}
	}
}

func TestDecimalPrecision(t *testing.T) {
	// Python's Decimal rounds 60 * 1.000...(30 nines) to 28 digits before int() truncates.
	r, _ := Parse("0." + strings.Repeat("9", 30) + " m")
	if r == nil || r.String() != "60" {
		t.Errorf("got %v, want 60", r)
	}
}

func TestOverflow(t *testing.T) {
	_, err := Parse(strings.Repeat("1", 1_000_001) + ".5 m")
	var pe *PyError
	if !errors.As(err, &pe) || pe.Type != "Overflow" {
		t.Errorf("got %v, want Overflow", err)
	}
}

func TestIntLimit(t *testing.T) {
	// int() refuses more than 4,300 digits, so the pattern is skipped and nothing parses.
	r, err := Parse(strings.Repeat("1", 4301) + " s")
	if r != nil || err != nil {
		t.Errorf("got %v, %v; want None", r, err)
	}
	r, _ = Parse(strings.Repeat("0", 4299) + "1 s")
	if r == nil || r.String() != "1" {
		t.Errorf("got %v, want 1", r)
	}
}

func TestCallTypeErrors(t *testing.T) {
	for _, c := range []struct {
		args   []any
		kwargs map[string]any
	}{
		{[]any{5}, nil},
		{[]any{nil}, nil},
		{nil, nil},
		{[]any{"1s", "seconds", 3}, nil},
		{[]any{"1s"}, map[string]any{"sval": "2s"}},
		{[]any{"1s"}, map[string]any{"unit": "s"}},
	} {
		_, err := Call("pytimeparse:parse", c.args, c.kwargs)
		var pe *PyError
		if !errors.As(err, &pe) || pe.Type != "TypeError" {
			t.Errorf("Call(%v, %v) = %v; want TypeError", c.args, c.kwargs, err)
		}
	}
	r, err := Call("pytimeparse.timeparse:timeparse", nil, map[string]any{"sval": "1:30", "granularity": "minutes"})
	if err != nil || r.String() != "5400" {
		t.Errorf("got %v, %v", r, err)
	}
}

func TestFloatSumIsCompensated(t *testing.T) {
	// Python 3.12+ adds floats in sum() with Neumaier compensation.
	got := pySum([]float64{1e16, 1.0, -1e16})
	if got != 1.0 {
		t.Errorf("pySum = %v, want 1", got)
	}
	if pySum([]float64{math.Inf(1), math.Inf(1)}) != math.Inf(1) {
		t.Error("an infinite sum must stay infinite")
	}
}
