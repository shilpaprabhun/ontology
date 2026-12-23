package shop

import (
	"cmp"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"time"
)

const (
	reportPeriod          = 48 * time.Hour
	purchaseLimitPeriod   = 30 * 24 * time.Hour
	refusalPeriod         = 180 * 24 * time.Hour
	refusalLimit          = 2
	cashOnDeliveryMaximum = "20000.00"
	goldSpend             = "25000.00"
	platinumSpend         = "75000.00"
)

// postalCode matches a six-digit Indian PIN code.
var postalCode = regexp.MustCompile(`^[1-9][0-9]{5}$`)

// key identifies a shipment or a return within its order.
type key struct{ orderID, id string }

// history links each order to what happened after placement.
type history struct {
	orders         map[string]Order
	payments       map[string]Payment
	shipments      map[key]Shipment
	returns        map[key]Return
	orderShipments map[string][]Shipment
	orderReturns   map[string][]Return // oldest request first
	customerOrders map[string][]Order
}

func (data Dataset) newHistory(orders map[string]Order, payments map[string]Payment) (*history, error) {
	h := &history{
		orders: orders, payments: payments,
		shipments: make(map[key]Shipment), returns: make(map[key]Return),
		orderShipments: make(map[string][]Shipment), orderReturns: make(map[string][]Return),
		customerOrders: make(map[string][]Order),
	}
	for _, order := range data.Orders {
		h.customerOrders[order.CustomerID] = append(h.customerOrders[order.CustomerID], order)
	}
	for _, shipment := range data.Shipments {
		id := key{shipment.OrderID, shipment.ID}
		if _, exists := h.shipments[id]; exists || shipment.ID == "" {
			return nil, fmt.Errorf("SHIP-01: blank or duplicate shipment %v", id)
		}
		h.shipments[id] = shipment
		h.orderShipments[shipment.OrderID] = append(h.orderShipments[shipment.OrderID], shipment)
	}
	for _, row := range data.Returns {
		id := key{row.OrderID, row.ID}
		if _, exists := h.returns[id]; exists || row.ID == "" {
			return nil, fmt.Errorf("RET-03: blank or duplicate return %v", id)
		}
		h.returns[id] = row
		h.orderReturns[row.OrderID] = append(h.orderReturns[row.OrderID], row)
	}
	for _, rows := range h.orderReturns {
		slices.SortFunc(rows, func(a, b Return) int {
			return cmp.Or(a.RequestedAt.Compare(b.RequestedAt), cmp.Compare(a.ID, b.ID))
		})
	}
	return h, nil
}

// quantities adds up a dispatch's units by SKU.
func quantities(lines []Selection) map[string]int {
	units := make(map[string]int, len(lines))
	for _, line := range lines {
		units[line.ProductID] += line.Quantity
	}
	return units
}

func (h *history) validateShipments() error {
	dispatched := make(map[string]map[string]int)
	replaced := make(map[key]bool)
	for id, shipment := range h.shipments {
		order, ok := h.orders[shipment.OrderID]
		if !ok || order.CancelledAt != nil || len(shipment.Lines) == 0 || shipment.DispatchedAt.Before(order.PlacedAt) {
			return fmt.Errorf("SHIP-01: invalid dispatch %v", id)
		}
		if shipment.DeliveredAt != nil && shipment.DeliveredAt.Before(shipment.DispatchedAt) {
			return fmt.Errorf("SHIP-01: delivery before dispatch for %v", id)
		}
		if shipment.RefusedAt != nil && (shipment.DeliveredAt != nil || shipment.RefusedAt.Before(shipment.DispatchedAt)) {
			return fmt.Errorf("SHIP-01: invalid refusal for %v", id)
		}
		if _, err := index(shipment.Lines, func(row Selection) string { return row.ProductID }); err != nil {
			return fmt.Errorf("SHIP-01: %w", err)
		}
		if shipment.ReplacementForReturnID != "" {
			returnID := key{shipment.OrderID, shipment.ReplacementForReturnID}
			exchange, ok := h.returns[returnID]
			if !ok || exchange.Resolution != ForExchange || replaced[returnID] || shipment.DispatchedAt.Before(exchange.RequestedAt) {
				return fmt.Errorf("RET-06: invalid replacement %v", id)
			}
			replaced[returnID] = true
			units := quantities(shipment.Lines)
			for _, line := range exchange.Lines {
				units[line.ProductID] -= line.Quantity
			}
			for sku, difference := range units {
				if difference != 0 {
					return fmt.Errorf("RET-06: replacement %v differs from the exchange for %s", id, sku)
				}
			}
			continue
		}
		if order.PaymentMethod == Prepaid {
			payment, paid := h.payments[order.ID]
			if !paid || shipment.DispatchedAt.Before(payment.CapturedAt) {
				return fmt.Errorf("SHIP-01: dispatch before payment for %v", id)
			}
		}
		if dispatched[order.ID] == nil {
			dispatched[order.ID] = make(map[string]int)
		} else if order.PaymentMethod == CashOnDelivery {
			return fmt.Errorf("SHIP-01: cash on delivery order %s has two dispatches", order.ID)
		}
		units := quantities(shipment.Lines)
		for _, line := range shipment.Lines {
			if line.Quantity <= 0 {
				return fmt.Errorf("SHIP-01: quantity must be positive for %v", id)
			}
			dispatched[order.ID][line.ProductID] += line.Quantity
		}
		for _, line := range order.Lines {
			if order.PaymentMethod == CashOnDelivery && units[line.ProductID] != line.Quantity {
				return fmt.Errorf("SHIP-01: cash on delivery order %s was not sent complete", order.ID)
			}
			units[line.ProductID] = 0
			if dispatched[order.ID][line.ProductID] > line.Quantity {
				return fmt.Errorf("SHIP-01: invalid cumulative shipment of SKU %s for order %s", line.ProductID, order.ID)
			}
		}
		for sku, quantity := range units {
			if quantity != 0 {
				return fmt.Errorf("SHIP-01: SKU %s is not on order %s", sku, order.ID)
			}
		}
	}
	for _, payment := range h.payments {
		if h.orders[payment.OrderID].PaymentMethod != CashOnDelivery {
			continue
		}
		delivered := false
		for _, shipment := range h.orderShipments[payment.OrderID] {
			delivered = delivered || shipment.ReplacementForReturnID == "" && shipment.DeliveredAt != nil &&
				!payment.CapturedAt.Before(*shipment.DeliveredAt)
		}
		if !delivered {
			return fmt.Errorf("PAY-01: cash captured before delivery of %s", payment.OrderID)
		}
	}
	return nil
}

func (h *history) returnWindow(orderID, sku string) int {
	for _, line := range h.orders[orderID].Lines {
		if line.ProductID == sku {
			return line.ReturnWindowDays
		}
	}
	return 0
}

func days(count int) time.Duration { return time.Duration(count) * 24 * time.Hour }

func (h *history) validateReturns(products map[string]Product) error {
	type unit struct {
		key
		sku string
	}
	returned := make(map[unit]int)
	for id, row := range h.returns {
		if row.Resolution != ForRefund && row.Resolution != ForExchange || len(row.Lines) == 0 {
			return fmt.Errorf("RET-03: invalid return %v", id)
		}
		seen := make(map[unit]bool)
		for _, line := range row.Lines {
			source := unit{key{row.OrderID, line.ShipmentID}, line.ProductID}
			shipment, ok := h.shipments[source.key]
			if !ok || shipment.DeliveredAt == nil || row.RequestedAt.Before(*shipment.DeliveredAt) || seen[source] {
				return fmt.Errorf("RET-01: return %v does not follow a delivery", id)
			}
			seen[source] = true
			returned[source] += line.Quantity
			if line.Quantity <= 0 || returned[source] > quantities(shipment.Lines)[line.ProductID] {
				return fmt.Errorf("RET-03: return %v exceeds the units delivered", id)
			}
			faulty := line.Reason == Damaged || line.Reason == WrongItem
			if !faulty && line.Reason != Unwanted || line.Condition != Opened && line.Condition != Unopened {
				return fmt.Errorf("RET-02: invalid reason or condition on return %v", id)
			}
			if row.Resolution == ForExchange && !faulty {
				return fmt.Errorf("RET-06: only damaged or wrong items can be exchanged on %v", id)
			}
			if faulty && !row.RequestedAt.After(shipment.DeliveredAt.Add(reportPeriod)) {
				continue
			}
			if !row.RequestedAt.Before(shipment.DeliveredAt.Add(days(h.returnWindow(row.OrderID, line.ProductID)))) {
				return fmt.Errorf("RET-01: return %v is outside its window", id)
			}
			if products[line.ProductID].Hygiene && line.Condition == Opened {
				return fmt.Errorf("RET-02: opened hygiene product on return %v", id)
			}
		}
	}
	return nil
}

// RefundDue is the amount owed for one return.
type RefundDue struct {
	ReturnID       string
	Item, Shipping Money
}

// RefundsDue applies RET-04 and RET-07 to an order's returns, oldest first.
// The coupon is nil when the order used none.
func (o Order) RefundsDue(returns []Return, coupon *Coupon) ([]RefundDue, error) {
	values, err := o.lineValues()
	if err != nil {
		return nil, err
	}
	currency := o.currency()
	shipping, err := o.ShippingCharge.minorUnitsIn(currency)
	if err != nil {
		return nil, err
	}
	minimum := new(big.Int)
	if coupon != nil {
		if minimum, err = coupon.MinimumSpend.minorUnitsIn(currency); err != nil {
			return nil, err
		}
	}
	paid, refunded := new(big.Int), new(big.Int)
	for _, value := range values {
		paid.Add(paid, value.net)
	}
	gone, faulty := make(map[string]int), make(map[string]int)
	var dues []RefundDue
	for _, row := range returns {
		if row.Resolution != ForRefund {
			continue
		}
		due := RefundDue{ReturnID: row.ID, Shipping: fromMinorUnits(new(big.Int), currency)}
		for _, line := range row.Lines {
			gone[line.ProductID] += line.Quantity
			if line.Reason == Damaged || line.Reason == WrongItem {
				faulty[line.ProductID] += line.Quantity
				due.Shipping = fromMinorUnits(shipping, currency)
			}
		}
		spend, withCoupon, withoutCoupon := new(big.Int), new(big.Int), new(big.Int)
		for i, line := range o.Lines {
			kept := line.Quantity - gone[line.ProductID]
			if kept < 0 {
				return nil, fmt.Errorf("RET-03: more units of %s returned than ordered on %s", line.ProductID, o.ID)
			}
			if values[i].net.Cmp(values[i].afterProduct) != 0 {
				spend.Add(spend, portion(values[i].afterProduct, kept+faulty[line.ProductID], line.Quantity))
			}
			withCoupon.Add(withCoupon, portion(values[i].net, kept, line.Quantity))
			withoutCoupon.Add(withoutCoupon, portion(values[i].afterProduct, kept, line.Quantity))
		}
		keptValue := withCoupon
		if coupon != nil && spend.Cmp(minimum) < 0 {
			keptValue = withoutCoupon
		}
		item := new(big.Int).Sub(paid, keptValue)
		item.Sub(item, refunded)
		if item.Sign() < 0 {
			item.SetInt64(0)
		}
		refunded.Add(refunded, item)
		due.Item = fromMinorUnits(item, currency)
		dues = append(dues, due)
		if due.Shipping.Equal(o.ShippingCharge) {
			shipping = new(big.Int) // refunded once per order
		}
	}
	return dues, nil
}

func (data Dataset) validateRefunds(h *history, coupons map[string]Coupon) error {
	seen := make(map[key]bool)
	for _, refund := range data.Refunds {
		id := key{refund.OrderID, refund.ReturnID}
		row, ok := h.returns[id]
		payment, paid := h.payments[refund.OrderID]
		if !ok || !paid || seen[id] || row.Resolution != ForRefund ||
			refund.RefundedAt.Before(row.RequestedAt) || refund.RefundedAt.Before(payment.CapturedAt) {
			return fmt.Errorf("PAY-03: invalid refund %v", id)
		}
		seen[id] = true
		order := h.orders[refund.OrderID]
		var coupon *Coupon
		if used, ok := coupons[order.CouponCode]; ok {
			coupon = &used
		}
		dues, err := order.RefundsDue(h.orderReturns[order.ID], coupon)
		if err != nil {
			return err
		}
		for _, due := range dues {
			if due.ReturnID != refund.ReturnID {
				continue
			}
			if !due.Item.Equal(refund.ItemAmount) {
				return fmt.Errorf("RET-04: item refund %v is %s, expected %s", id, refund.ItemAmount.Amount, due.Item.Amount)
			}
			if !due.Shipping.Equal(refund.ShippingAmount) {
				return fmt.Errorf("RET-07: shipping refund %v is %s, expected %s", id, refund.ShippingAmount.Amount, due.Shipping.Amount)
			}
		}
	}
	return nil
}

// loyaltyTier applies CUST-01 at one moment.
func (h *history) loyaltyTier(customerID string, at time.Time) (Tier, error) {
	spend := new(big.Int)
	from := at.AddDate(-1, 0, 0)
	for _, order := range h.customerOrders[customerID] {
		if _, paid := h.payments[order.ID]; !paid {
			continue
		}
		values, err := order.lineValues()
		if err != nil {
			return "", err
		}
		for _, shipment := range h.orderShipments[order.ID] {
			if shipment.DeliveredAt == nil || shipment.DeliveredAt.Before(from) {
				continue
			}
			units := quantities(shipment.Lines)
			for _, row := range h.orderReturns[order.ID] {
				for _, line := range row.Lines {
					if line.ShipmentID == shipment.ID && !row.RequestedAt.After(at) {
						units[line.ProductID] -= line.Quantity
					}
				}
			}
			for i, line := range order.Lines {
				closed := shipment.DeliveredAt.Add(max(reportPeriod, days(line.ReturnWindowDays)))
				if units[line.ProductID] <= 0 || closed.After(at) {
					continue
				}
				if order.currency() != ShopCurrency {
					return "", fmt.Errorf("CUST-01: order %s is not in the shop currency", order.ID)
				}
				spend.Add(spend, portion(values[i].net, units[line.ProductID], line.Quantity))
			}
		}
	}
	for _, level := range []struct {
		tier    Tier
		minimum string
	}{{Platinum, platinumSpend}, {Gold, goldSpend}} {
		minimum, err := Money{Amount: level.minimum, Currency: ShopCurrency}.minorUnits()
		if err != nil {
			return "", err
		}
		if spend.Cmp(minimum) >= 0 {
			return level.tier, nil
		}
	}
	return Silver, nil
}

// validatePlacement checks what each order needed when it was placed. The dataset
// holds one version of its products, customers and service areas, so that version is
// taken as the one in force at placement.
func (data Dataset) validatePlacement(h *history, products map[string]Product, customers map[string]Customer, totals map[string]Money) error {
	areas, err := index(data.ServiceAreas, func(row ServiceArea) string { return row.PostalCode })
	if err != nil {
		return fmt.Errorf("ORD-02: service areas: %w", err)
	}
	for _, area := range data.ServiceAreas {
		if !postalCode.MatchString(area.PostalCode) {
			return fmt.Errorf("ORD-02: invalid postal code %q", area.PostalCode)
		}
	}
	cashMaximum, err := Money{Amount: cashOnDeliveryMaximum, Currency: ShopCurrency}.minorUnits()
	if err != nil {
		return err
	}
	for _, order := range data.Orders {
		area, served := areas[order.DeliveryPostalCode]
		if !served {
			return fmt.Errorf("ORD-02: %s has no service area", order.ID)
		}
		if order.PaymentMethod != Prepaid && order.PaymentMethod != CashOnDelivery {
			return fmt.Errorf("PAY-02: invalid payment method on %s", order.ID)
		}
		if order.CancelledAt != nil && order.CancelledAt.Before(order.PlacedAt) {
			return fmt.Errorf("ORD-04: %s was cancelled before placement", order.ID)
		}
		cash := order.PaymentMethod == CashOnDelivery
		if cash {
			total, err := totals[order.ID].minorUnitsIn(ShopCurrency)
			if err != nil {
				return err
			}
			refusals := 0
			for _, earlier := range h.customerOrders[order.CustomerID] {
				for _, shipment := range h.orderShipments[earlier.ID] {
					if shipment.RefusedAt != nil && shipment.RefusedAt.Before(order.PlacedAt) &&
						!shipment.RefusedAt.Before(order.PlacedAt.Add(-refusalPeriod)) {
						refusals++
					}
				}
			}
			if !area.CashOnDelivery || total.Cmp(cashMaximum) > 0 || refusals >= refusalLimit {
				return fmt.Errorf("PAY-02: %s cannot use cash on delivery", order.ID)
			}
		}
		for _, line := range order.Lines {
			product := products[line.ProductID]
			if line.ReturnWindowDays < 0 {
				return fmt.Errorf("RET-01: negative return window on %s", order.ID)
			}
			if cash && !product.CashOnDeliveryAllowed {
				return fmt.Errorf("PAY-02: %s excludes cash on delivery", product.ID)
			}
			if age := customers[order.CustomerID].VerifiedMinimumAge; product.MinimumAge != nil && (age == nil || *age < *product.MinimumAge) {
				return fmt.Errorf("CAT-04: customer on %s is not verified for %s", order.ID, product.ID)
			}
			if product.PurchaseLimit == nil || order.CancelledAt != nil {
				continue
			}
			units := 0
			for _, other := range h.customerOrders[order.CustomerID] {
				if other.CancelledAt != nil || other.PlacedAt.After(order.PlacedAt) || other.PlacedAt.Before(order.PlacedAt.Add(-purchaseLimitPeriod)) {
					continue
				}
				for _, bought := range other.Lines {
					if bought.ProductID == product.ID {
						units += bought.Quantity
					}
				}
			}
			if units > *product.PurchaseLimit {
				return fmt.Errorf("INV-04: %s exceeds the purchase limit of %s", order.ID, product.ID)
			}
		}
	}
	return nil
}

// validateReservations checks the stored available quantity against INV-02.
func (data Dataset) validateReservations(h *history) error {
	reserved := make(map[string]int)
	for _, order := range data.Orders {
		if order.CancelledAt != nil {
			continue
		}
		for _, line := range order.Lines {
			reserved[line.ProductID] += line.Quantity
		}
		replaced := make(map[string]bool)
		for _, shipment := range h.orderShipments[order.ID] {
			if shipment.ReplacementForReturnID != "" {
				replaced[shipment.ReplacementForReturnID] = true
				continue
			}
			for _, line := range shipment.Lines {
				reserved[line.ProductID] -= line.Quantity
			}
		}
		for _, row := range h.orderReturns[order.ID] {
			if row.Resolution != ForExchange || replaced[row.ID] {
				continue
			}
			for _, line := range row.Lines {
				reserved[line.ProductID] += line.Quantity
			}
		}
	}
	for _, row := range data.Stock {
		if available := max(0, row.OnHandQuantity-reserved[row.ProductID]-row.SafetyStock); row.AvailableQuantity != available {
			return fmt.Errorf("INV-02: %s has %d available, expected %d", row.ProductID, row.AvailableQuantity, available)
		}
	}
	return nil
}
