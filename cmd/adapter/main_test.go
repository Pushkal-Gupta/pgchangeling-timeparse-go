package main

// Replays every tape through the adapter's JSON layer (request line in, answer line out),
// comparing exactly: the same exception type, or a result of the same type and value.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type recorded struct {
	Result json.RawMessage `json:"result"`
	Error  *string         `json:"error"`
}

func sameNumber(want, got string) bool {
	if want == "null" || got == "null" {
		return want == got
	}
	wf, gf := strings.ContainsAny(want, ".eE"), strings.ContainsAny(got, ".eE")
	if wf != gf {
		return false // an int where Python gave a float, or the reverse
	}
	if wf {
		a, err1 := strconv.ParseFloat(want, 64)
		b, err2 := strconv.ParseFloat(got, 64)
		return err1 == nil && err2 == nil && math.Float64bits(a) == math.Float64bits(b)
	}
	a, ok1 := new(big.Int).SetString(want, 10)
	b, ok2 := new(big.Int).SetString(got, 10)
	return ok1 && ok2 && a.Cmp(b) == 0
}

func TestAdapterReplaysTapes(t *testing.T) {
	tapes, _ := filepath.Glob("../../shadow/*.jsonl")
	tapes = withoutLedger(tapes)
	if len(tapes) == 0 {
		t.Skip("no tapes")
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
				var want recorded
				if err := json.Unmarshal(line, &want); err != nil {
					t.Fatalf("line %d: %v", total, err)
				}
				out := answer(line)
				var got map[string]json.RawMessage
				if err := json.Unmarshal([]byte(out), &got); err != nil {
					t.Fatalf("line %d: answer is not JSON: %s", total, out)
				}
				res, hasResult := got["result"]
				gotErr, hasErr := got["error"]
				ok := false
				switch {
				case want.Error != nil:
					ok = hasErr && string(gotErr) == strconv.Quote(*want.Error)
				case hasResult && !hasErr:
					w := strings.TrimSpace(string(want.Result))
					if w == "" {
						w = "null"
					}
					if strings.HasPrefix(w, `"`) {
						// exact_repr:timeparse_repr (qa/oracle/exact_repr.py): repr() text,
						// compared character for character.
						var ws, gs string
						ok = json.Unmarshal([]byte(w), &ws) == nil &&
							json.Unmarshal(res, &gs) == nil && ws == gs
						break
					}
					ok = sameNumber(w, strings.TrimSpace(string(res)))
				}
				if !ok {
					bad++
					if bad <= 10 {
						t.Errorf("line %d: got %s", total, out)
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
