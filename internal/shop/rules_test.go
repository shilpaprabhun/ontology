package shop_test

import (
	"strings"
	"testing"
	"time"

	"github.com/shilpaprabhun/ontology/internal/shop"
)

func inr(amount string) shop.Money { return shop.Money{Amount: amount, Currency: "INR"} }

func orderByID(t *testing.T, data *shop.Dataset, id string) *shop.Order {
	return find(t, data.Orders, func(row shop.Order) bool { return row.ID == id })
}

func productByID(t *testing.T, data *shop.Dataset, id string) *shop.Product {
	return find(t, data.Products, func(row shop.Product) bool { return row.ID == id })
}

func returnByKey(t *testing.T, data *shop.Dataset, orderID, id string) *shop.Return {
	return find(t, data.Returns, func(row shop.Return) bool { return row.OrderID == orderID && row.ID == id })
}

func shipmentByKey(t *testing.T, data *shop.Dataset, orderID, id string) *shop.Shipment {
	return find(t, data.Shipments, func(row shop.Shipment) bool { return row.OrderID == orderID && row.ID == id })
}

func TestRejectBrokenRules(t *testing.T) {
	cases := []struct {
		name, rule string
		change     func(*testing.T, *shop.Dataset)
	}{
		{"category cycle", "CAT-02", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Categories, func(row shop.Category) bool { return row.ID == "cat-electronics" }).ParentID = "cat-computers"
		}},
		{"top-level category without a policy", "CAT-02", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Categories, func(row shop.Category) bool { return row.ID == "cat-home" }).ReturnPolicyID = ""
		}},
		{"product in a parent category", "CAT-02", func(_ *testing.T, data *shop.Dataset) {
			data.Products[0].CategoryID = "cat-electronics"
		}},
		{"buyer of an adult game is not verified", "CAT-04", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Customers, func(row shop.Customer) bool { return row.ID == "customer-1010" }).VerifiedMinimumAge = nil
		}},
		{"available stock ignores reservations", "INV-02", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Stock, func(row shop.Stock) bool { return row.ProductID == "sku-samsung-galaxy-s24-256gb" }).AvailableQuantity++
		}},
		{"purchase limit", "INV-04", func(t *testing.T, data *shop.Dataset) {
			limit := 1
			productByID(t, data, "sku-atomic-habits").PurchaseLimit = &limit
		}},
		{"coupon below its minimum spend", "PROMO-01", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Coupons, func(row shop.Coupon) bool { return row.Code == "READMORE15" }).MinimumSpend = inr("798.01")
		}},
		{"tier coupon used by a Silver customer", "PROMO-01", func(t *testing.T, data *shop.Dataset) {
			delivered := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
			shipmentByKey(t, data, "order-1018", "shipment-a").DeliveredAt = &delivered
		}},
		{"worse promotion chosen", "PROMO-02", func(t *testing.T, data *shop.Dataset) {
			line := &orderByID(t, data, "order-1067").Lines[0]
			line.PromotionID, line.ProductDiscount, line.CouponDiscount = "promo-diwali-puma", inr("300.00"), inr("276.57")
		}},
		{"uneven coupon split", "PROMO-04", func(t *testing.T, data *shop.Dataset) {
			lines := orderByID(t, data, "order-1064").Lines
			lines[0].CouponDiscount, lines[1].CouponDiscount = inr("250.00"), inr("250.00")
		}},
		{"payment of a cancelled order", "PAY-01", func(_ *testing.T, data *shop.Dataset) {
			at := time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
			data.Payments = append(data.Payments, shop.Payment{OrderID: "order-1071", CapturedAmount: inr("4499.00"), CapturedAt: at})
		}},
		{"payment without the shipping charge", "MONEY-01", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Payments, func(row shop.Payment) bool { return row.OrderID == "order-1064" }).CapturedAmount = inr("4500.00")
		}},
		{"cash captured before delivery", "PAY-01", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Payments, func(row shop.Payment) bool { return row.OrderID == "order-1068" }).CapturedAt =
				time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
		}},
		{"cash where the area excludes it", "PAY-02", func(t *testing.T, data *shop.Dataset) {
			orderByID(t, data, "order-1070").DeliveryPostalCode = "194101"
		}},
		{"unserved postal code", "ORD-02", func(t *testing.T, data *shop.Dataset) {
			orderByID(t, data, "order-1070").DeliveryPostalCode = "999999"
		}},
		{"cancelled before placement", "ORD-04", func(t *testing.T, data *shop.Dataset) {
			order := orderByID(t, data, "order-1071")
			at := order.PlacedAt.Add(-time.Second)
			order.CancelledAt = &at
		}},
		{"shipment both delivered and refused", "SHIP-01", func(t *testing.T, data *shop.Dataset) {
			shipment := shipmentByKey(t, data, "order-1069", "shipment-a")
			shipment.DeliveredAt = shipment.RefusedAt
		}},
		{"prepaid dispatch without payment", "SHIP-01", func(t *testing.T, data *shop.Dataset) {
			orderByID(t, data, "order-1070").PaymentMethod = shop.Prepaid
		}},
		{"return after the window", "RET-01", func(t *testing.T, data *shop.Dataset) {
			returnByKey(t, data, "order-1043", "return-a").RequestedAt = time.Date(2026, 12, 5, 12, 51, 0, 0, time.UTC)
		}},
		{"opened hygiene product returned as unwanted", "RET-02", func(t *testing.T, data *shop.Dataset) {
			returnByKey(t, data, "order-1049", "return-a").Lines[0].Reason = shop.Unwanted
		}},
		{"more units returned than delivered", "RET-03", func(t *testing.T, data *shop.Dataset) {
			returnByKey(t, data, "order-1026", "return-a").Lines[0].Quantity = 3
		}},
		{"refund ignores the lost coupon", "RET-04", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Refunds, func(row shop.Refund) bool { return row.OrderID == "order-1064" && row.ReturnID == "return-a" }).ItemAmount = inr("1800.00")
		}},
		{"unwanted item exchanged", "RET-06", func(t *testing.T, data *shop.Dataset) {
			returnByKey(t, data, "order-1066", "return-a").Lines[0].Reason = shop.Unwanted
		}},
		{"replacement of a different size", "RET-06", func(t *testing.T, data *shop.Dataset) {
			shipmentByKey(t, data, "order-1066", "shipment-b").Lines[0].Quantity = 2
		}},
		{"shipping kept for a damaged item", "RET-07", func(t *testing.T, data *shop.Dataset) {
			find(t, data.Refunds, func(row shop.Refund) bool { return row.OrderID == "order-1065" }).ShippingAmount = inr("0.00")
		}},
		{"refund of an exchange", "PAY-03", func(_ *testing.T, data *shop.Dataset) {
			data.Refunds = append(data.Refunds, shop.Refund{OrderID: "order-1066", ReturnID: "return-a", ItemAmount: inr("0.00"),
				ShippingAmount: inr("0.00"), RefundedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := seed(t)
			tc.change(t, &data)
			if err := data.Validate(); err == nil || !strings.Contains(err.Error(), tc.rule) {
				t.Fatalf("got %v, want rejection under %s", err, tc.rule)
			}
		})
	}
}

// The amounts come from the refund example in contracts/domain-model.md.
func TestRefundExample(t *testing.T) {
	data := seed(t)
	coupon := find(t, data.Coupons, func(row shop.Coupon) bool { return row.Code == "DIWALI500" })
	order := orderByID(t, &data, "order-1064")
	if total, err := order.Total(); err != nil || total != inr("4600.00") {
		t.Fatalf("ORD-05: total %v, %v", total, err)
	}
	const jacket, shoes = "sku-wildcraft-rain-jacket-m", "sku-sparx-running-shoes-men-9"
	give := func(id, sku string, reason shop.ReturnReason, resolution shop.Resolution) shop.Return {
		return shop.Return{ID: id, Resolution: resolution, Lines: []shop.ReturnLine{{ProductID: sku, Quantity: 1, Reason: reason}}}
	}
	type due struct{ item, shipping string }
	cases := []struct {
		name    string
		returns []shop.Return
		want    []due
	}{
		{"unwanted shoes, then the jacket", []shop.Return{give("a", shoes, shop.Unwanted, shop.ForRefund), give("b", jacket, shop.Unwanted, shop.ForRefund)},
			[]due{{"1500.00", "0.00"}, {"3000.00", "0.00"}}},
		{"damaged shoes", []shop.Return{give("a", shoes, shop.Damaged, shop.ForRefund)}, []due{{"1800.00", "100.00"}}},
		{"shipping is refunded once", []shop.Return{give("a", shoes, shop.Damaged, shop.ForRefund), give("b", jacket, shop.WrongItem, shop.ForRefund)},
			[]due{{"1800.00", "100.00"}, {"2700.00", "0.00"}}},
		{"exchanged shoes", []shop.Return{give("a", shoes, shop.Damaged, shop.ForExchange)}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := order.RefundsDue(tc.returns, coupon)
			if err != nil || len(got) != len(tc.want) {
				t.Fatalf("got %v, %v", got, err)
			}
			for i, want := range tc.want {
				if got[i].Item != inr(want.item) || got[i].Shipping != inr(want.shipping) {
					t.Errorf("refund %d is %+v, want %+v", i+1, got[i], want)
				}
			}
		})
	}
}
