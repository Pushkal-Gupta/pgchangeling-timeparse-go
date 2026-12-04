package timeparse

import "fmt"

// Names under which the tapes record the function: the module function, and the
// package's alias `pytimeparse.parse`.
var callNames = map[string]bool{
	"pytimeparse.timeparse:timeparse": true,
	"pytimeparse:parse":               true,
	"timeparse":                       true,
	"parse":                           true,
}

// ErrUnsupported is returned by Call for a function name the port does not have.
var ErrUnsupported = fmt.Errorf("timeparse: unsupported function")

// Call calls timeparse(sval, granularity="seconds") the way Python would with JSON
// arguments: args and kwargs are bound as Python binds them, and a wrong argument raises
// the TypeError the original raises. A nil *Result with a nil error is None.
func Call(fn string, args []any, kwargs map[string]any) (*Result, error) {
	if !callNames[fn] {
		return nil, ErrUnsupported
	}
	typeErr := func(msg string) (*Result, error) { return nil, &PyError{"TypeError", msg} }
	if len(args) > 2 {
		return typeErr(fmt.Sprintf("timeparse() takes from 1 to 2 positional arguments but %d were given", len(args)))
	}
	params := []string{"sval", "granularity"}
	bound := map[string]any{}
	for i, a := range args {
		bound[params[i]] = a
	}
	for k, v := range kwargs {
		if k != "sval" && k != "granularity" {
			return typeErr(fmt.Sprintf("timeparse() got an unexpected keyword argument '%s'", k))
		}
		if _, dup := bound[k]; dup {
			return typeErr(fmt.Sprintf("timeparse() got multiple values for argument '%s'", k))
		}
		bound[k] = v
	}
	raw, ok := bound["sval"]
	if !ok {
		return typeErr("timeparse() missing 1 required positional argument: 'sval'")
	}
	sval, ok := raw.(string)
	if !ok {
		return typeErr("expected string or bytes-like object")
	}
	// granularity is only ever compared with == "minutes"; any other value means seconds.
	gran := "seconds"
	if g, ok := bound["granularity"].(string); ok {
		gran = g
	}
	return Timeparse(sval, gran)
}
