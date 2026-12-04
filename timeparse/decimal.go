package timeparse

import (
	"math/big"
	"strings"
)

// decimal is the part of Python's decimal.Decimal that timeparse uses, in the default
// context: 28 significant digits, ROUND_HALF_EVEN, Emax 999999 with Overflow trapped.
// The value is coef * 10**exp, with coef >= 0 (timeparse never makes a negative one).
type decimal struct {
	coef *big.Int
	exp  int
}

const (
	decPrec = 28
	decEmax = 999999
)

var bigTen = big.NewInt(10)

func newDecimal(n int64) *decimal { return &decimal{big.NewInt(n), 0} }

// parseDecimal is Decimal(v) for a string of decimal digits and dots: exact, and false
// where Python raises InvalidOperation ("." alone, or more than one dot).
func parseDecimal(v string) (*decimal, bool) {
	a := toASCII(v)
	whole, frac, _ := strings.Cut(a, ".")
	if strings.Contains(frac, ".") || whole+frac == "" {
		return nil, false
	}
	n, ok := new(big.Int).SetString(whole+frac, 10)
	if !ok {
		return nil, false
	}
	return &decimal{n, -len(frac)}, true
}

func numDigits(n *big.Int) int {
	if n.Sign() == 0 {
		return 1
	}
	// Estimate from the bit length, then correct by one if needed.
	d := int(float64(n.BitLen())*0.30102999566398120) + 1
	p := new(big.Int).Exp(bigTen, big.NewInt(int64(d-1)), nil)
	if n.CmpAbs(p) < 0 {
		return d - 1
	}
	if n.CmpAbs(p.Mul(p, bigTen)) >= 0 {
		return d + 1
	}
	return d
}

// round keeps decPrec significant digits, ties to even, and raises Overflow (trapped in
// the default context) when the adjusted exponent passes Emax.
func (d *decimal) round() (*decimal, error) {
	nd := numDigits(d.coef)
	if nd > decPrec {
		drop := nd - decPrec
		div := new(big.Int).Exp(bigTen, big.NewInt(int64(drop)), nil)
		q, r := new(big.Int).QuoRem(d.coef, div, new(big.Int))
		half := r.Lsh(r, 1).Cmp(div)
		if half > 0 || half == 0 && q.Bit(0) == 1 {
			q.Add(q, big.NewInt(1))
		}
		d = &decimal{q, d.exp + drop}
		if numDigits(q) > decPrec { // 999...9 rounded up to 10**28
			d = &decimal{q.Quo(q, bigTen), d.exp + 1}
		}
	}
	if d.coef.Sign() != 0 && d.exp+numDigits(d.coef)-1 > decEmax {
		return nil, &PyError{"Overflow", "[<class 'decimal.Overflow'>]"}
	}
	return d, nil
}

func (d *decimal) mul(o *decimal) (*decimal, error) {
	return (&decimal{new(big.Int).Mul(d.coef, o.coef), d.exp + o.exp}).round()
}

func (d *decimal) add(o *decimal) (*decimal, error) {
	a, b := d, o
	if a.exp > b.exp {
		a, b = b, a
	}
	scaled := new(big.Int).Mul(b.coef, new(big.Int).Exp(bigTen, big.NewInt(int64(b.exp-a.exp)), nil))
	return (&decimal{scaled.Add(scaled, a.coef), a.exp}).round()
}

// truncate is int(d): the integer part, rounded toward zero.
func (d *decimal) truncate() *big.Int {
	if d.exp >= 0 {
		return new(big.Int).Mul(d.coef, new(big.Int).Exp(bigTen, big.NewInt(int64(d.exp)), nil))
	}
	return new(big.Int).Quo(d.coef, new(big.Int).Exp(bigTen, big.NewInt(int64(-d.exp)), nil))
}
