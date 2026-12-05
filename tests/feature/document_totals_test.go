package feature_test

import (
	"testing"

	"go.laravel.com/numeric"

	"app/actions"
)

func lines(pairs ...string) []actions.ItemInput {
	items := make([]actions.ItemInput, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		items = append(items, actions.ItemInput{
			Description: "item",
			Quantity:    numeric.MustParse(pairs[i]),
			UnitPrice:   numeric.MustParse(pairs[i+1]),
		})
	}

	return items
}

func TestDocumentTotals(t *testing.T) {
	seven := numeric.MustParse("7.00")

	tests := []struct {
		name     string
		items    []actions.ItemInput
		vat      bool
		amounts  []string
		subtotal string
		vatAmt   string
		total    string
	}{
		{"line rounds half away from zero", lines("1.5", "33.33"), false, []string{"50.00"}, "50.00", "0.00", "50.00"},
		{"line tie rounds away from zero, not to even", lines("0.5", "0.05"), false, []string{"0.03"}, "0.03", "0.00", "0.03"},
		{"VAT tie rounds away from zero, not to even", lines("1", "1.50"), true, []string{"1.50"}, "1.50", "0.11", "1.61"},
		{"non VAT business has no VAT", lines("2", "99.99"), false, []string{"199.98"}, "199.98", "0.00", "199.98"},
		{"VAT on 99.99 rounds up", lines("1", "99.99"), true, []string{"99.99"}, "99.99", "7.00", "106.99"},
		{"VAT on 0.07 rounds down to zero", lines("1", "0.07"), true, []string{"0.07"}, "0.07", "0.00", "0.07"},
		{"VAT rounds the sum, not each line", lines("1", "0.07", "1", "0.07", "1", "0.07"), true, []string{"0.07", "0.07", "0.07"}, "0.21", "0.01", "0.22"},
		{"many lines sum exactly", lines(repeat("1", "0.10", 100)...), false, nil, "10.00", "0.00", "10.00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subtotal, vat, total, amounts := actions.DocumentTotals(tt.items, tt.vat, seven)

			if subtotal.String() != tt.subtotal || vat.String() != tt.vatAmt || total.String() != tt.total {
				t.Errorf("got subtotal %s, vat %s, total %s; want %s, %s, %s", subtotal, vat, total, tt.subtotal, tt.vatAmt, tt.total)
			}
			if tt.amounts != nil {
				for i, want := range tt.amounts {
					if amounts[i].String() != want {
						t.Errorf("amount %d is %s, want %s", i, amounts[i], want)
					}
				}
			}
			if len(amounts) != len(tt.items) {
				t.Errorf("got %d amounts for %d items", len(amounts), len(tt.items))
			}
		})
	}
}

func repeat(quantity, price string, count int) []string {
	pairs := make([]string, 0, count*2)
	for range count {
		pairs = append(pairs, quantity, price)
	}

	return pairs
}

func mustDecimal(text string) numeric.Decimal {
	return numeric.MustParse(text)
}
