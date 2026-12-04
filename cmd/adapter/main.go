// Command adapter is the JSON-lines program the PGchangeling replay talks to: one request
// per line on stdin, {"fn", "args", "kwargs"}, one answer per line on stdout:
// {"result": ...}, {"error": "<Python exception type>"} or {"unsupported": true}.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"

	"github.com/Pushkal-Gupta/pgchangeling-timeparse-go/timeparse"
)

// exactRepr is the release-testing oracle qa/oracle/exact_repr.py: repr() of timeparse()'s
// answer, recorded on the original. Answered with Result.String(), it lets the replay compare
// a float's text exactly instead of within a relative 1e-9.
const exactRepr = "exact_repr:timeparse_repr"

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	for {
		line, err := in.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			out.WriteString(answer(line))
			out.WriteByte('\n')
			_ = out.Flush()
		}
		if err != nil {
			return
		}
	}
}

func answer(line []byte) string {
	var req struct {
		Fn     string         `json:"fn"`
		Args   []any          `json:"args"`
		Kwargs map[string]any `json:"kwargs"`
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	if err := dec.Decode(&req); err != nil {
		return `{"unsupported": true}`
	}
	fn := req.Fn
	if fn == exactRepr {
		fn = "pytimeparse.timeparse:timeparse"
	}
	res, err := timeparse.Call(fn, req.Args, req.Kwargs)
	var pe *timeparse.PyError
	switch {
	case errors.As(err, &pe):
		b, _ := json.Marshal(map[string]string{"error": pe.Type})
		return string(b)
	case err != nil:
		return `{"unsupported": true}`
	case req.Fn == exactRepr:
		b, _ := json.Marshal(res.String())
		return `{"result": ` + string(b) + `}`
	case res == nil:
		return `{"result": null}`
	case res.IsFloat && math.IsInf(res.Float, 0):
		// Python's json module reads Infinity; the recorder never writes it.
		if res.Float > 0 {
			return `{"result": Infinity}`
		}
		return `{"result": -Infinity}`
	}
	return `{"result": ` + res.String() + `}`
}
