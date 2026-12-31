package httpapi

import "testing"

func TestShareRoundsToTheNearestHundredth(t *testing.T) {
	for _, tc := range []struct {
		cost  int64
		n, of int32
		want  int64
	}{
		{200000, 3, 10, 60000}, // 10 for 2,000: 3 are 600
		{100, 1, 3, 33},        // 0.333…
		{200, 1, 3, 67},        // 0.666…
		{1, 1, 2, 1},           // half goes up
	} {
		if got := share(tc.cost, tc.n, tc.of); got != tc.want {
			t.Errorf("share(%d, %d, %d) = %d, want %d", tc.cost, tc.n, tc.of, got, tc.want)
		}
	}
	if got := share(maxCost, 1_000_000, 1_000_000); got != maxCost { // the product passes 64 bits
		t.Errorf("large share = %d, want %d", got, int64(maxCost))
	}
}

func TestCostSumIsPerCurrency(t *testing.T) {
	s := costSum{}
	for _, m := range []*money{{100, "IDR"}, {5, "USD"}, nil, {50, "IDR"}} {
		s.add(m)
	}
	if len(s.Totals) != 2 || s.Totals[0] != (money{150, "IDR"}) || s.Totals[1] != (money{5, "USD"}) || s.Unpriced != 1 {
		t.Errorf("got %+v", s)
	}
}

func TestPriceInput(t *testing.T) {
	n := int64(-1)
	if (&priceInput{Cost: &n}).clean() == "" {
		t.Error("a negative price is accepted")
	}
	if (&priceInput{Currency: "XQQ"}).clean() == "" {
		t.Error("an unknown currency is accepted")
	}
	in := priceInput{Currency: " idr "}
	if msg := in.clean(); msg != "" || in.Currency != "IDR" {
		t.Errorf("idr: %q %q", in.Currency, msg)
	}
}
