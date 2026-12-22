package shop

import (
	"reflect"
	"strings"
	"testing"
)

func TestSeedBusinessCases(t *testing.T) {
	data := Seed()
	if err := data.Validate(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(data, Seed()) {
		t.Fatal("seed changed between calls")
	}
	counts := []int{len(data.Categories), len(data.Brands), len(data.Products), len(data.Prices), len(data.Customers),
		len(data.Carts), len(data.Orders), len(data.Stock), len(data.Payments), len(data.Shipments)}
	want := []int{20, 25, 500, 500, 1000, 600, 3000, 500, 2400, 2100}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("seed counts %v, want %v", counts, want)
	}
	empty, lone, split := 0, 0, 0
	for _, cart := range data.Carts {
		if len(cart.Lines) == 0 {
			empty++
		}
	}
	dispatches := make(map[string]int)
	for _, dispatch := range data.Shipments {
		dispatches[dispatch.OrderID]++
	}
	for _, count := range dispatches {
		switch count {
		case 1:
			lone++
		case 2:
			split++
		default:
			t.Fatalf("unexpected number of shipments %d", count)
		}
	}
	if empty != 50 || lone != 1500 || split != 300 {
		t.Fatalf("empty carts/single dispatch orders/split orders = %d/%d/%d", empty, lone, split)
	}
	total, err := data.Orders[0].Total()
	if err != nil || total != (Money{Amount: "900.00", Currency: "INR"}) || data.Payments[0].CapturedAmount != total {
		t.Fatalf("ORD-01 and MONEY-01: total=%+v payment=%+v err=%v", total, data.Payments[0], err)
	}
}

func TestRejectInvalidRecords(t *testing.T) {
	cases := []struct {
		rule   string
		change func(*Dataset)
	}{
		{"CAT-01", func(data *Dataset) { data.Products[0].Description = "  " }},
		{"CAT-01", func(data *Dataset) { data.Products[0].BrandName = "Unknown Brand" }},
		{"MONEY-01", func(data *Dataset) { data.Prices[0].ListPrice.Currency = "ZZZ" }},
		{"MONEY-01", func(data *Dataset) { data.Prices[0].ListPrice.Currency = "" }},
		{"MONEY-01", func(data *Dataset) { data.Prices[0].ListPrice.Amount = "20.001" }},
		{"INV-01", func(data *Dataset) { data.Stock[0].AvailableQuantity = -1 }},
		{"CART-01", func(data *Dataset) { data.Carts[0].Lines[0].Quantity = 0 }},
		{"ORD-01", func(data *Dataset) { data.Orders[0].Lines = nil }},
		{"PAY-01", func(data *Dataset) { data.Payments[0].CapturedAt = data.Orders[0].PlacedAt.Add(-1) }},
		{"MONEY-01", func(data *Dataset) { data.Payments[0].CapturedAmount.Currency = "USD" }},
		{"SHIP-01", func(data *Dataset) { data.Shipments[1].Lines[0].Quantity = 2 }},
	}
	for _, tc := range cases {
		t.Run(tc.rule, func(t *testing.T) {
			data := Seed()
			tc.change(&data)
			if err := data.Validate(); err == nil || !strings.Contains(err.Error(), tc.rule) {
				t.Fatalf("got %v, want rejection under %s", err, tc.rule)
			}
		})
	}
}
