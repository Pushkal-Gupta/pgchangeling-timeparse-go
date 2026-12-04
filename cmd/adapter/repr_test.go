package main

// The release-testing oracle qa/oracle/exact_repr.py records repr(timeparse(...)) on the
// original, so the replay compares a float's text digit for digit instead of within its
// relative 1e-9. The adapter answers the same name with Result.String(). The expected
// texts below are the original's repr(), run on Python 3.14.7.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExactRepr(t *testing.T) {
	big := "1" + strings.Repeat("0", 306)
	huge := "15" + strings.Repeat("0", 307) + ".5"
	cases := []struct{ in, want string }{
		// Neumaier compensation: the compensation is exactly 1 and moves the last bit.
		{"25450516009 w 0.016666666666666666 m 2.0 s", `{"result": "1.5392472082243204e+16"}`},
		// Compensation that is not 0 or 1.
		{"85.81390 w 85657725448833660.63 d 1 h 34.497128 m 7.766676 s", `{"result": "7.40082747877928e+21"}`},
		// Two finite terms whose sum overflows: the infinite compensation is dropped.
		{big + " m " + huge + " s", `{"result": "inf"}`},
		{"-" + big + " m " + huge + " s", `{"result": "-inf"}`},
		{"0.0001 s", `{"result": "0.0001"}`},
		{"0.00001 s", `{"result": "1e-05"}`},
		{"9999999999999999.5 s", `{"result": "1e+16"}`},
		{"1.5 s", `{"result": "1.5"}`},
		{"1:24", `{"result": "84"}`},
		{"nonsense", `{"result": "None"}`},
	}
	for _, c := range cases {
		req, _ := json.Marshal(map[string]any{"fn": "exact_repr:timeparse_repr", "args": []any{c.in}, "kwargs": map[string]any{}})
		if got := answer(req); got != c.want {
			t.Errorf("%.40q: got %s, want %s", c.in, got, c.want)
		}
	}
	req := `{"fn": "exact_repr:timeparse_repr", "args": [42], "kwargs": {}}`
	if got := answer([]byte(req)); got != `{"error":"TypeError"}` {
		t.Errorf("42: got %s, want a TypeError", got)
	}
}
