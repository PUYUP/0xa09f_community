// Package qty is a quantity that need not be a whole number: 3.5 L of oil,
// 1.5 m of wire, 2.25 h of work. Kept in thousandths, so sums are exact.
package qty

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// Qty is a quantity in thousandths: 3.5 is Qty(3500).
type Qty int64

// Of is n whole ones.
func Of(n int64) Qty { return Qty(n * 1000) }

// Hours is a time in hours, to the nearest hundredth: 100 minutes is 1.67.
func Hours(minutes int64) Qty { return Qty((minutes*100 + 30) / 60 * 10) }

// MaxOf bounds what Parse accepts (far above any limit checked elsewhere).
const maxWhole = 1_000_000_000

var errQty = errors.New("not a quantity: a number with at most three decimals")

// Parse reads "3.5" or "-2"; at most three decimals.
func Parse(s string) (Qty, error) {
	s = strings.TrimSpace(s)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, dec, hasDec := strings.Cut(s, ".")
	if whole == "" || (hasDec && dec == "") || strings.Trim(whole+dec, "0123456789") != "" {
		return 0, errQty
	}
	dec = strings.TrimRight(dec, "0")
	if len(dec) > 3 {
		return 0, errQty
	}
	n, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || n > maxWhole {
		return 0, errQty
	}
	var d int64
	if dec != "" {
		d, _ = strconv.ParseInt((dec + "00")[:3], 10, 64)
	}
	q := Qty(n*1000 + d)
	if neg {
		q = -q
	}
	return q, nil
}

// String: "3.5", "2", "-0.25".
func (q Qty) String() string {
	sign, n := "", int64(q)
	if n < 0 {
		sign, n = "-", -n
	}
	out := sign + strconv.FormatInt(n/1000, 10)
	if d := n % 1000; d != 0 {
		out += "." + strings.TrimRight(fmt.Sprintf("%03d", d), "0")
	}
	return out
}

// With is the quantity with its unit: "3.5 L"; pieces are just the number.
func (q Qty) With(unit string) string {
	if unit == "" || unit == "pcs" {
		return q.String()
	}
	return q.String() + " " + Label(unit)
}

// Times is q at each, in the smallest unit of money, rounded to the nearest.
func (q Qty) Times(each int64) int64 { return Share(each, q, Of(1)) }

// Share is cost * n / of, rounded to the nearest (big: the product can pass
// 64 bits).
func Share(cost int64, n, of Qty) int64 {
	num := new(big.Int).Mul(big.NewInt(cost), big.NewInt(2*int64(n)))
	num.Add(num, big.NewInt(int64(of)))
	return num.Quo(num, big.NewInt(2*int64(of))).Int64()
}

// ---- JSON: a plain number -----------------------------------------------------------

func (q Qty) MarshalJSON() ([]byte, error) { return []byte(q.String()), nil }

func (q *Qty) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "null" {
		return nil
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && strings.ContainsAny(s, "eE") { // 1e3
		s = strconv.FormatFloat(f, 'f', -1, 64)
	}
	v, err := Parse(s)
	if err != nil {
		return err
	}
	*q = v
	return nil
}

// ---- Postgres NUMERIC ---------------------------------------------------------------

func (q *Qty) ScanNumeric(v pgtype.Numeric) error {
	if !v.Valid || v.NaN || v.InfinityModifier != pgtype.Finite {
		return errors.New("qty: cannot read NULL, NaN or infinity")
	}
	n := new(big.Int).Set(v.Int)
	for e := v.Exp + 3; e != 0; {
		if e > 0 {
			n.Mul(n, big.NewInt(10))
			e--
			continue
		}
		var rest big.Int
		if n.QuoRem(n, big.NewInt(10), &rest); rest.Sign() != 0 {
			return errQty
		}
		e++
	}
	if !n.IsInt64() {
		return errQty
	}
	*q = Qty(n.Int64())
	return nil
}

func (q Qty) NumericValue() (pgtype.Numeric, error) {
	return pgtype.Numeric{Int: big.NewInt(int64(q)), Exp: -3, Valid: true}, nil
}

// ---- units and where a part comes from ------------------------------------------------

// Units are what a stock counts, as stored (the CHECK part_unit in 00062).
var Units = []string{"pcs", "set", "pair", "roll", "sheet", "box", "tube", "can", "mm", "cm", "m", "in", "ft", "m2", "ft2",
	"mL", "L", "floz", "qt", "gal", "g", "kg", "oz", "lb"}

var unitSet = func() map[string]bool {
	m := map[string]bool{}
	for _, u := range Units {
		m[u] = true
	}
	return m
}()

// ValidUnit: one of Units.
func ValidUnit(u string) bool { return unitSet[u] }

// Label is a unit as people write it.
func Label(u string) string {
	switch u {
	case "m2":
		return "m²"
	case "ft2":
		return "ft²"
	case "floz":
		return "fl oz"
	}
	return u
}

// Origins: where a part comes from (the CHECK part_origin in 00062).
var Origins = map[string]string{"new": "New", "nos": "New old stock", "reproduction": "Reproduction", "used": "Used", "donor": "From a donor", "refurbished": "Refurbished"}
