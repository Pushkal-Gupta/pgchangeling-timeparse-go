package timeparse

// Replays the recorded tapes in shadow/ with go test, without PGchangeling. Stricter
// than its replay: a result must have the same type (int or float) and the same value
// exactly, bit for bit for floats, not within a tolerance.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type tapeCall struct {
	Fn     string          `json:"fn"`
	Args   []any           `json:"args"`
	Kwargs map[string]any  `json:"kwargs"`
	Result json.RawMessage `json:"result"`
	Error  *string         `json:"error"`
}

// sameResult says whether got is exactly the value the original recorded as want.
func sameResult(want json.RawMessage, got *Result) bool {
	w := strings.TrimSpace(string(want))
	if w == "" || w == "null" {
		return got == nil
	}
	if got == nil {
		return false
	}
	if strings.ContainsAny(w, ".eE") {
		f, err := strconv.ParseFloat(w, 64)
		return err == nil && got.IsFloat && math.Float64bits(f) == math.Float64bits(got.Float)
	}
	n, ok := new(big.Int).SetString(w, 10)
	return ok && !got.IsFloat && n.Cmp(got.Int) == 0
}

func TestTapes(t *testing.T) {
	tapes, _ := filepath.Glob("../shadow/*.jsonl")
	tapes = withoutLedger(tapes)
	qa, _ := filepath.Glob("../shadow/qa/*.jsonl") // the release-testing tapes (qa/spec.toml)
	tapes = append(tapes, qa...)
	if len(tapes) == 0 {
		t.Skip("no tapes in ../shadow")
	}
	for _, path := range tapes {
		t.Run(filepath.Base(path), func(t *testing.T) {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sc := bufio.NewScanner(f)
			sc.Buffer(make([]byte, 1<<20), 1<<26)
			total, bad := 0, 0
			for sc.Scan() {
				line := sc.Bytes()
				if len(bytes.TrimSpace(line)) == 0 {
					continue
				}
				total++
				var c tapeCall
				dec := json.NewDecoder(bytes.NewReader(line))
				dec.UseNumber()
				if err := dec.Decode(&c); err != nil {
					t.Fatalf("line %d: %v", total, err)
				}
				fn, exact := c.Fn, c.Fn == "exact_repr:timeparse_repr"
				if exact { // qa/oracle/exact_repr.py: repr() of the original's answer
					fn = "pytimeparse.timeparse:timeparse"
				}
				got, gotErr := Call(fn, c.Args, c.Kwargs)
				var pe *PyError
				ok := false
				switch {
				case c.Error != nil:
					ok = errors.As(gotErr, &pe) && pe.Type == *c.Error
				case gotErr == nil && exact:
					var want string
					ok = json.Unmarshal(c.Result, &want) == nil && want == got.String()
				case gotErr == nil:
					ok = sameResult(c.Result, got)
				}
				if !ok {
					bad++
					if bad <= 10 {
						arg := strings.TrimSpace(string(line))
						if len(arg) > 160 {
							arg = arg[:160] + "..."
						}
						t.Errorf("line %d: %s: got %v, %v", total, arg, got, gotErr)
					}
				}
			}
			if err := sc.Err(); err != nil {
				t.Fatal(err)
			}
			t.Logf("%d of %d calls match", total-bad, total)
		})
	}
}
