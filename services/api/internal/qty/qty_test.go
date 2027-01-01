package qty

import (
	"encoding/json"
	"math/big"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]Qty{"3.5": 3500, "2": 2000, "-2": -2000, "0.125": 125, "1.500": 1500, "0": 0, "-0.25": -250, " 7 ": 7000} {
		if got, err := Parse(in); err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", ".5", "5.", "1.2345", "1,5", "NaN", "--1", "+1", "1e3", "99999999999999999999", "0x10"} {
		if got, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) = %d, want an error", in, got)
		}
	}
}

func TestStringAndJSON(t *testing.T) {
	for q, want := range map[Qty]string{3500: "3.5", 2000: "2", -250: "-0.25", 5: "0.005", 0: "0", -1000: "-1"} {
		b, err := json.Marshal(q)
		if q.String() != want || err != nil || string(b) != want {
			t.Errorf("%d: %s, %s, %v; want %s", int64(q), q, b, err, want)
		}
		var back Qty
		if err := json.Unmarshal(b, &back); err != nil || back != q {
			t.Errorf("%s does not come back: %v, %v", want, back, err)
		}
	}
	var q Qty
	if err := json.Unmarshal([]byte("1e3"), &q); err != nil || q != Of(1000) {
		t.Errorf("1e3: %v, %v", q, err)
	}
	if json.Unmarshal([]byte("1.23456"), &q) == nil || json.Unmarshal([]byte("true"), &q) == nil {
		t.Error("too many decimals, or no number, must be refused")
	}
	if Qty(3500).With("L") != "3.5 L" || Of(2).With("pcs") != "2" || Of(4).With("") != "4" || Of(1).With("floz") != "1 fl oz" {
		t.Error("With")
	}
}

func TestHours(t *testing.T) {
	for minutes, want := range map[int64]string{60: "1", 90: "1.5", 135: "2.25", 1: "0.02", 20: "0.33", 40: "0.67", 0: "0"} {
		if got := Hours(minutes).String(); got != want {
			t.Errorf("%d minutes = %s h; want %s", minutes, got, want)
		}
	}
}

func TestMoney(t *testing.T) {
	if got := Qty(3500).Times(1299); got != 4547 { // 45.465 rounds up
		t.Errorf("3.5 x 12.99 = %d", got)
	}
	for _, c := range []struct {
		cost  int64
		n, of Qty
		want  int64
	}{
		{200000, Of(3), Of(10), 60000}, // 10 for 2,000: 3 are 600
		{100, Of(1), Of(3), 33},        // 0.333…
		{200, Of(1), Of(3), 67},        // 0.666…
		{1, Of(1), Of(2), 1},           // half goes up
		{5000, 1500, 2500, 3000},       // 1.5 m of the 2.5 m bought
	} {
		if got := Share(c.cost, c.n, c.of); got != c.want {
			t.Errorf("Share(%d, %v, %v) = %d, want %d", c.cost, c.n, c.of, got, c.want)
		}
	}
	if got := Share(100_000_000_000_000, Of(1_000_000), Of(1_000_000)); got != 100_000_000_000_000 {
		t.Errorf("the largest price: %d", got)
	}
}

func TestNumeric(t *testing.T) {
	for _, c := range []struct {
		n    int64
		exp  int32
		want Qty
		bad  bool
	}{{35, -1, 3500, false}, {3500, -3, 3500, false}, {2, 0, 2000, false}, {2, 3, Of(2000), false}, {35000, -4, 3500, false}, {12345, -4, 0, true}} {
		var q Qty
		err := q.ScanNumeric(pgtype.Numeric{Int: big.NewInt(c.n), Exp: c.exp, Valid: true})
		if (err != nil) != c.bad || (!c.bad && q != c.want) {
			t.Errorf("%de%d = %v, %v; want %v", c.n, c.exp, q, err, c.want)
		}
	}
	var q Qty
	if q.ScanNumeric(pgtype.Numeric{}) == nil {
		t.Error("NULL must be refused")
	}
	if v, _ := Qty(3500).NumericValue(); v.Int.Int64() != 3500 || v.Exp != -3 {
		t.Errorf("3.5 as NUMERIC: %v", v)
	}
}

func TestUnits(t *testing.T) {
	if !ValidUnit("pcs") || !ValidUnit("L") || ValidUnit("") || ValidUnit("bag") {
		t.Error("ValidUnit")
	}
}
