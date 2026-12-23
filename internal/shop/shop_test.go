package shop_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/shilpaprabhun/ontology/fixtures"
	"github.com/shilpaprabhun/ontology/internal/shop"
)

func seed(t *testing.T) shop.Dataset {
	t.Helper()
	data, err := fixtures.Seed()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func find[T any](t *testing.T, rows []T, match func(T) bool) *T {
	t.Helper()
	for i := range rows {
		if match(rows[i]) {
			return &rows[i]
		}
	}
	t.Fatal("seed record not found")
	return nil
}

func TestSeedBusinessCases(t *testing.T) {
	data := seed(t)
	if err := data.Validate(); err != nil {
		t.Fatal(err)
	}
	counts := []int{len(data.Categories), len(data.Brands), len(data.Products), len(data.Prices), len(data.Customers),
		len(data.Carts), len(data.Orders), len(data.Stock), len(data.Payments), len(data.Shipments),
		len(data.ReturnPolicies), len(data.ServiceAreas), len(data.Promotions), len(data.Coupons), len(data.Returns), len(data.Refunds)}
	want := []int{26, 83, 117, 117, 40, 27, 74, 117, 67, 72, 4, 15, 4, 3, 8, 5}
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
	if empty != 3 || lone != 58 || split != 7 {
		t.Fatalf("empty carts/single dispatch orders/split orders = %d/%d/%d", empty, lone, split)
	}
	order := find(t, data.Orders, func(row shop.Order) bool { return row.ID == "order-1050" })
	payment := find(t, data.Payments, func(row shop.Payment) bool { return row.OrderID == "order-1050" })
	total, err := order.Total()
	if err != nil || total != (shop.Money{Amount: "900.00", Currency: "INR"}) || payment.CapturedAmount != total {
		t.Fatalf("ORD-01 and MONEY-01: total=%+v payment=%+v err=%v", total, payment, err)
	}
}

func TestRejectInvalidRecords(t *testing.T) {
	cases := []struct {
		rule   string
		change func(*testing.T, *shop.Dataset)
	}{
		{"CAT-01", func(_ *testing.T, data *shop.Dataset) { data.Products[0].Description = "  " }},
		{"CAT-01", func(_ *testing.T, data *shop.Dataset) { data.Products[0].BrandName = "Unknown Brand" }},
		{"CAT-01", func(_ *testing.T, data *shop.Dataset) { data.Products[0].CategoryID = "cat-unlisted" }},
		{"MONEY-01", func(_ *testing.T, data *shop.Dataset) { data.Prices[0].ListPrice.Currency = "ZZZ" }},
		{"MONEY-01", func(_ *testing.T, data *shop.Dataset) { data.Prices[0].ListPrice.Currency = "" }},
		{"MONEY-01", func(_ *testing.T, data *shop.Dataset) { data.Prices[0].ListPrice.Amount = "20.001" }},
		{"INV-01", func(_ *testing.T, data *shop.Dataset) { data.Stock[0].AvailableQuantity = -1 }},
		{"CART-01", func(_ *testing.T, data *shop.Dataset) { data.Carts[0].Lines[0].Quantity = 0 }},
		{"ORD-01", func(_ *testing.T, data *shop.Dataset) { data.Orders[0].Lines = nil }},
		{"PAY-01", func(_ *testing.T, data *shop.Dataset) {
			data.Payments[0].CapturedAt = data.Orders[0].PlacedAt.Add(-1)
		}},
		{"MONEY-01", func(_ *testing.T, data *shop.Dataset) { data.Payments[0].CapturedAmount.Currency = "USD" }},
		{"SHIP-01", func(t *testing.T, data *shop.Dataset) {
			second := find(t, data.Shipments, func(row shop.Shipment) bool {
				return row.OrderID == "order-1050" && row.ID == "shipment-b"
			})
			second.Lines[0].Quantity = 2
		}},
	}
	for _, tc := range cases {
		t.Run(tc.rule, func(t *testing.T) {
			data := seed(t)
			tc.change(t, &data)
			if err := data.Validate(); err == nil || !strings.Contains(err.Error(), tc.rule) {
				t.Fatalf("got %v, want rejection under %s", err, tc.rule)
			}
		})
	}
}
