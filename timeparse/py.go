package timeparse

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// translate rewrites a Python re pattern (as pytimeparse writes them, compiled with
// re.IGNORECASE) into Go syntax: \d and \s become the exact Unicode sets Python uses, and
// each letter becomes the set of characters Python's case folding lets it match. Group
// names, escapes other than \d and \s, and everything else pass through.
func translate(p string) string {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case c == '\\' && i+1 < len(p):
			i++
			switch p[i] {
			case 'd':
				b.WriteString(wrap(classBody(pyDigits), inClass))
			case 's':
				b.WriteString(wrap(classBody(pySpaces), inClass))
			default:
				b.WriteByte('\\')
				b.WriteByte(p[i])
			}
		case c == '[':
			inClass = true
			b.WriteByte(c)
		case c == ']':
			inClass = false
			b.WriteByte(c)
		case c == '(' && strings.HasPrefix(p[i:], "(?P<"):
			end := strings.IndexByte(p[i:], '>')
			b.WriteString(p[i : i+end+1])
			i += end
		case c >= 'a' && c <= 'z' && !inClass:
			folds, ok := pyFold[rune(c)]
			if !ok {
				panic("timeparse: no case table for " + string(c))
			}
			b.WriteByte('[')
			for _, r := range folds {
				fmt.Fprintf(&b, `\x{%X}`, r)
			}
			b.WriteByte(']')
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func wrap(body string, inClass bool) string {
	if inClass {
		return body
	}
	return "[" + body + "]"
}

func classBody(rs [][2]rune) string {
	var b strings.Builder
	for _, r := range rs {
		if r[0] == r[1] {
			fmt.Fprintf(&b, `\x{%X}`, r[0])
		} else {
			fmt.Fprintf(&b, `\x{%X}-\x{%X}`, r[0], r[1])
		}
	}
	return b.String()
}

func inRanges(rs [][2]rune, r rune) bool {
	i := sort.Search(len(rs), func(i int) bool { return rs[i][1] >= r })
	return i < len(rs) && rs[i][0] <= r
}

// isPySpace is str.isspace for one character.
func isPySpace(r rune) bool { return inRanges(pySpaces, r) }

// digitValue is the value of a Unicode decimal digit (str.isdecimal).
func digitValue(r rune) (int, bool) {
	if r >= '0' && r <= '9' {
		return int(r - '0'), true
	}
	if r < 0x80 || !inRanges(pyDigits, r) {
		return 0, false
	}
	i := sort.Search(len(pyDigitZeros), func(i int) bool { return pyDigitZeros[i] > r }) - 1
	return int(r - pyDigitZeros[i]), true
}

// pySum is Python 3.12+'s sum() of floats starting from the int 0: Neumaier's
// compensated summation, the compensation added at the end only when it is finite.
func pySum(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	f, c := xs[0], 0.0 // 0 + the first float is exact
	for _, x := range xs[1:] {
		t := f + x
		if math.Abs(f) >= math.Abs(x) {
			c += (f - t) + x
		} else {
			c += (x - t) + f
		}
		f = t
	}
	if c != 0 && !math.IsInf(c, 0) && !math.IsNaN(c) {
		f += c
	}
	return f
}

// floatRepr is Python's repr() of a float: the shortest text that reads back the same,
// in positional notation from 1e-4 up to 1e16 and with an exponent outside it.
func floatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	s := strconv.FormatFloat(f, 'e', -1, 64) // d.ddde+XX or d.ddde-XX
	mant, exps, _ := strings.Cut(s, "e")
	exp, _ := strconv.Atoi(exps)
	neg := strings.HasPrefix(mant, "-")
	mant = strings.TrimPrefix(mant, "-")
	digits := strings.Replace(mant, ".", "", 1)
	sign := ""
	if neg {
		sign = "-"
	}
	if exp < -4 || exp >= 16 {
		m := digits[:1]
		if len(digits) > 1 {
			m += "." + digits[1:]
		}
		es := "+"
		if exp < 0 {
			es, exp = "-", -exp
		}
		return fmt.Sprintf("%s%se%s%02d", sign, m, es, exp)
	}
	if exp < 0 {
		return sign + "0." + strings.Repeat("0", -exp-1) + digits
	}
	if len(digits) <= exp+1 {
		return sign + digits + strings.Repeat("0", exp+1-len(digits)) + ".0"
	}
	return sign + digits[:exp+1] + "." + digits[exp+1:]
}
