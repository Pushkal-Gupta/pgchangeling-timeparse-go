// Package timeparse is a Go port of pytimeparse 1.1.10's timeparse(): it reads a time
// expression such as "1h30m", "1:24" or "2 days, 5 hours" and returns a number of seconds,
// as the Python original does: an int where it can, a float where seconds are fractional,
// and nothing (None) when no pattern matches.
package timeparse

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// The patterns, copied from pytimeparse/timeparse.py and translated to Go below.
const (
	pySign      = `(?P<sign>[+-])?`
	pyWeeks     = `(?P<weeks>[\d.]+)\s*(?:w|wks?|weeks?)`
	pyDays      = `(?P<days>[\d.]+)\s*(?:d|dys?|days?)`
	pyHours     = `(?P<hours>[\d.]+)\s*(?:h|hrs?|hours?)`
	pyMins      = `(?P<mins>[\d.]+)\s*(?:m|(mins?)|(minutes?))`
	pySecs      = `(?P<secs>[\d.]+)\s*(?:s|secs?|seconds?)`
	pySeps      = `[,/]`
	pySecClock  = `:(?P<secs>\d{2}(?:\.\d+)?)`
	pyMinClock  = `(?P<mins>\d{1,2}):(?P<secs>\d{2}(?:\.\d+)?)`
	pyHourClock = `(?P<hours>\d+):(?P<mins>\d{2}):(?P<secs>\d{2}(?:\.\d+)?)`
	pyDayClock  = `(?P<days>\d+)[:-](?P<hours>\d{2}):` + `(?P<mins>\d{2}):(?P<secs>\d{2}(?:\.\d+)?)`
)

func opt(x string) string    { return `(?:` + x + `)?` }
func optsep(x string) string { return `(?:` + x + `\s*(?:` + pySeps + `\s*)?)?` }

var pyTimeFormats = []string{
	optsep(pyWeeks) + `\s*` + optsep(pyDays) + `\s*` + optsep(pyHours) + `\s*` + optsep(pyMins) + `\s*` + opt(pySecs),
	pyMinClock,
	optsep(pyWeeks) + `\s*` + optsep(pyDays) + `\s*` + pyHourClock,
	pyDayClock,
	pySecClock,
}

var compiledFormats = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(pyTimeFormats))
	for i, f := range pyTimeFormats {
		// Python: re.compile(r"\s*" + timefmt + r"\s*$", re.I), used with .match().
		out[i] = regexp.MustCompile(`^` + translate(`\s*`+f+`\s*`) + `$`)
	}
	return out
}()

// multipliers in the order Python's groupdict() lists the groups.
var multipliers = map[string]int64{
	"weeks": 60 * 60 * 24 * 7,
	"days":  60 * 60 * 24,
	"hours": 60 * 60,
	"mins":  60,
	"secs":  1,
}

// Result is what timeparse returns when a pattern matches: an int (Int) or a float
// (Float, with IsFloat set). A nil *Result is Python's None.
type Result struct {
	IsFloat bool
	Int     *big.Int
	Float   float64
}

// String is Python's repr() of the result.
func (r *Result) String() string {
	if r == nil {
		return "None"
	}
	if r.IsFloat {
		return floatRepr(r.Float)
	}
	return r.Int.String()
}

// Seconds is the result as a float64, for callers that do not need Python's types.
func (r *Result) Seconds() float64 {
	if r.IsFloat {
		return r.Float
	}
	f, _ := new(big.Float).SetInt(r.Int).Float64()
	return f
}

// PyError is the Python exception the original raises for the same input.
type PyError struct{ Type, Msg string }

func (e *PyError) Error() string { return e.Type + ": " + e.Msg }

// Parse is timeparse(sval) with the default granularity, "seconds".
func Parse(sval string) (*Result, error) { return Timeparse(sval, "seconds") }

// field is one entry of Python's match.groupdict(): a value, or None (set false).
type field struct {
	name string
	val  string
	set  bool
}

// Timeparse is timeparse(sval, granularity). With granularity "minutes", a lone "m:ss"
// clock is read as hours and minutes. The only error is decimal.Overflow, raised by the
// original for numbers with about a million digits.
func Timeparse(sval, granularity string) (*Result, error) {
	sign, rest := splitSign(sval)
	if !hasNonSpace(rest) { // match.group(0).strip() is empty for every pattern
		return nil, nil
	}
	for _, re := range compiledFormats {
		m := re.FindStringSubmatchIndex(rest)
		if m == nil {
			continue
		}
		var fields []field
		for i, name := range re.SubexpNames() {
			if name == "" || i == 0 {
				continue
			}
			f := field{name: name}
			if m[2*i] >= 0 {
				f.val, f.set = rest[m[2*i]:m[2*i+1]], true
			}
			fields = append(fields, f)
		}
		if granularity == "minutes" {
			fields = interpretAsMinutes(rest, fields)
		}
		r, ok, err := evaluate(fields)
		if err != nil {
			return nil, err
		}
		if !ok { // ValueError or InvalidOperation: try the next pattern
			continue
		}
		if sign < 0 {
			if r.IsFloat {
				r.Float = -r.Float
			} else {
				r.Int.Neg(r.Int)
			}
		}
		return r, nil
	}
	return nil, nil
}

// splitSign is COMPILED_SIGN: leading space, an optional sign, more space, the rest.
func splitSign(s string) (int, string) {
	s = trimLeftSpace(s)
	sign := 1
	if s != "" && (s[0] == '+' || s[0] == '-') {
		if s[0] == '-' {
			sign = -1
		}
		s = trimLeftSpace(s[1:])
	}
	return sign, s
}

func trimLeftSpace(s string) string {
	return strings.TrimLeftFunc(s, isPySpace)
}

func hasNonSpace(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return !isPySpace(r) }) >= 0
}

func lookup(fields []field, name string) int {
	for i, f := range fields {
		if f.name == name {
			return i
		}
	}
	return -1
}

func isNone(fields []field, name string) bool {
	i := lookup(fields, name)
	return i < 0 || !fields[i].set
}

// interpretAsMinutes is _interpret_as_minutes: "1:24" becomes 1 hour 24 minutes.
func interpretAsMinutes(sval string, fields []field) []field {
	if strings.Count(sval, ":") != 1 || strings.Contains(sval, ".") ||
		!isNone(fields, "hours") || !isNone(fields, "days") || !isNone(fields, "weeks") ||
		isNone(fields, "mins") {
		return fields
	}
	mins := fields[lookup(fields, "mins")]
	secs := field{}
	if i := lookup(fields, "secs"); i >= 0 {
		secs = fields[i]
	}
	// mdict["hours"] = mdict["mins"]: an existing key keeps its place, a new one goes last.
	if i := lookup(fields, "hours"); i >= 0 {
		fields[i] = field{"hours", mins.val, mins.set}
	} else {
		fields = append(fields, field{"hours", mins.val, mins.set})
	}
	fields[lookup(fields, "mins")] = field{"mins", secs.val, secs.set}
	if i := lookup(fields, "secs"); i >= 0 { // mdict.pop("secs")
		fields = append(fields[:i:i], fields[i+1:]...)
	}
	return fields
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if _, ok := digitValue(r); !ok {
			return false
		}
	}
	return true
}

// evaluate is the try block of timeparse. ok is false where Python raises ValueError or
// InvalidOperation, which the original catches to try the next pattern.
func evaluate(fields []field) (*Result, bool, error) {
	allDigits := true
	for _, f := range fields {
		if f.set && !isDigits(f.val) {
			allDigits = false
		}
	}
	si := lookup(fields, "secs")
	switch {
	case allDigits:
		sum := new(big.Int)
		for _, f := range fields {
			if !f.set {
				continue
			}
			n, ok := pyInt(f.val)
			if !ok {
				return nil, false, nil
			}
			sum.Add(sum, n.Mul(n, big.NewInt(multipliers[f.name])))
		}
		return &Result{Int: sum}, true, nil
	case si < 0 || !fields[si].set || isDigits(fields[si].val):
		var total *decimal
		var products []*decimal
		for _, f := range fields {
			if f.name == "secs" || !f.set {
				continue
			}
			d, ok := parseDecimal(f.val)
			if !ok {
				return nil, false, nil
			}
			p, err := d.mul(newDecimal(multipliers[f.name]))
			if err != nil {
				return nil, false, err
			}
			products = append(products, p)
		}
		total = newDecimal(0) // sum() starts from the int 0
		for _, p := range products {
			var err error
			if total, err = total.add(p); err != nil {
				return nil, false, err
			}
		}
		out := total.truncate()
		if si < 0 {
			// mdict["secs"] after _interpret_as_minutes popped it: KeyError. All the
			// fields are digits whenever secs is popped, so this is never reached.
			return nil, false, &PyError{"KeyError", "'secs'"}
		}
		if fields[si].set {
			n, ok := pyInt(fields[si].val)
			if !ok {
				return nil, false, nil
			}
			out.Add(out, n)
		}
		return &Result{Int: out}, true, nil
	default:
		var terms []float64
		for _, f := range fields {
			if !f.set {
				continue
			}
			x, ok := pyFloat(f.val)
			if !ok {
				return nil, false, nil
			}
			terms = append(terms, float64(multipliers[f.name])*x)
		}
		return &Result{IsFloat: true, Float: pySum(terms)}, true, nil
	}
}

// pyInt is int(v, 10) for a string of decimal digits, with Python's limit of 4,300
// digits (leading zeros count).
func pyInt(v string) (*big.Int, bool) {
	a := toASCII(v)
	if len(a) > 4300 {
		return nil, false
	}
	n, ok := new(big.Int).SetString(a, 10)
	return n, ok
}

// pyFloat is float(v) for a string of decimal digits and dots.
func pyFloat(v string) (float64, bool) {
	a := toASCII(v)
	if strings.Count(a, ".") > 1 || a == "." {
		return 0, false
	}
	f, err := strconv.ParseFloat(a, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return f, true // overflow to inf, as Python's float() does
		}
		return 0, false
	}
	return f, true
}

// toASCII maps every Unicode decimal digit to its ASCII digit; other runes are kept.
func toASCII(v string) string {
	ascii := true
	for i := 0; i < len(v); i++ {
		if v[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return v
	}
	var b strings.Builder
	for _, r := range v {
		if d, ok := digitValue(r); ok {
			b.WriteByte(byte('0' + d))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
