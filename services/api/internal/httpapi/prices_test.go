package httpapi

import "testing"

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
