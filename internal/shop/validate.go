package shop

import (
	"fmt"
	"strings"
)

func index[T any](rows []T, key func(T) string) (map[string]T, error) {
	byID := make(map[string]T, len(rows))
	for _, row := range rows {
		id := key(row)
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("blank business key")
		}
		if _, exists := byID[id]; exists {
			return nil, fmt.Errorf("duplicate business key %s", id)
		}
		byID[id] = row
	}
	return byID, nil
}

func (data Dataset) Validate() error {
	categories, err := index(data.Categories, func(row Category) string { return row.ID })
	if err != nil {
		return fmt.Errorf("categories: %w", err)
	}
	brands, err := index(data.Brands, func(row Brand) string { return row.ID })
	if err != nil {
		return fmt.Errorf("brands: %w", err)
	}
	tree, err := data.validateCategories(categories)
	if err != nil {
		return err
	}
	products, err := index(data.Products, func(row Product) string { return row.ID })
	if err != nil {
		return fmt.Errorf("products: %w", err)
	}
	for _, product := range data.Products {
		brand, ok := brands[product.BrandID]
		if !ok || strings.TrimSpace(brand.Name) == "" || product.BrandName != brand.Name ||
			strings.TrimSpace(product.Description) == "" {
			return fmt.Errorf("CAT-01: invalid description or brand for %s", product.ID)
		}
		if _, ok := categories[product.CategoryID]; !ok {
			return fmt.Errorf("CAT-01: missing category for %s", product.ID)
		}
		if tree.hasChildren[product.CategoryID] {
			return fmt.Errorf("CAT-02: %s belongs to a category with children", product.ID)
		}
		if product.MinimumAge != nil && *product.MinimumAge <= 0 {
			return fmt.Errorf("CAT-04: invalid minimum age for %s", product.ID)
		}
		if product.PurchaseLimit != nil && *product.PurchaseLimit <= 0 {
			return fmt.Errorf("INV-04: invalid purchase limit for %s", product.ID)
		}
	}

	prices, err := index(data.Prices, func(row Price) string { return row.ProductID })
	if err != nil || len(prices) != len(products) {
		return fmt.Errorf("MONEY-01: expected one current price per SKU")
	}
	priceBySKU := make(map[string]Money, len(prices))
	for _, price := range data.Prices {
		if _, ok := products[price.ProductID]; !ok {
			return fmt.Errorf("MONEY-01: unknown priced SKU %s", price.ProductID)
		}
		if err := price.ListPrice.Validate(); err != nil {
			return fmt.Errorf("price %s: %w", price.ProductID, err)
		}
		priceBySKU[price.ProductID] = price.ListPrice
	}
	stock, err := index(data.Stock, func(row Stock) string { return row.ProductID })
	if err != nil || len(stock) != len(products) {
		return fmt.Errorf("INV-01: expected one stock record per SKU")
	}
	for _, row := range data.Stock {
		if _, ok := products[row.ProductID]; !ok || row.AvailableQuantity < 0 || row.OnHandQuantity < 0 || row.SafetyStock < 0 {
			return fmt.Errorf("INV-01: invalid stock for %s", row.ProductID)
		}
	}

	customers, err := index(data.Customers, func(row Customer) string { return row.ID })
	if err != nil {
		return fmt.Errorf("customers: %w", err)
	}
	for _, customer := range customers {
		if strings.TrimSpace(customer.DisplayName) == "" {
			return fmt.Errorf("customer %s has a blank display name", customer.ID)
		}
		if customer.VerifiedMinimumAge != nil && *customer.VerifiedMinimumAge <= 0 {
			return fmt.Errorf("CAT-04: invalid verified age for %s", customer.ID)
		}
	}
	offers, err := data.validateOffers(tree, products, brands)
	if err != nil {
		return err
	}
	if _, err := index(data.Carts, func(row Cart) string { return row.CustomerID }); err != nil {
		return fmt.Errorf("CART-01: %w", err)
	}
	for _, cart := range data.Carts {
		if _, ok := customers[cart.CustomerID]; !ok {
			return fmt.Errorf("CART-01: unknown customer %s", cart.CustomerID)
		}
		if _, err := index(cart.Lines, func(row Selection) string { return row.ProductID }); err != nil {
			return fmt.Errorf("CART-01: %w", err)
		}
		if _, err := cart.Quote(priceBySKU); err != nil {
			return fmt.Errorf("CART-01: cart %s: %w", cart.CustomerID, err)
		}
		if _, ok := offers.coupons[cart.CouponCode]; cart.CouponCode != "" && !ok {
			return fmt.Errorf("PROMO-01: unknown coupon in cart %s", cart.CustomerID)
		}
	}

	orders, err := index(data.Orders, func(row Order) string { return row.ID })
	if err != nil {
		return fmt.Errorf("ORD-01: %w", err)
	}
	totals := make(map[string]Money, len(orders))
	for _, order := range data.Orders {
		if _, ok := customers[order.CustomerID]; !ok || order.PlacedAt.IsZero() || len(order.Lines) == 0 {
			return fmt.Errorf("ORD-01: invalid order %s", order.ID)
		}
		if _, err := index(order.Lines, func(row OrderLine) string { return row.ProductID }); err != nil {
			return fmt.Errorf("ORD-01: %w", err)
		}
		for _, line := range order.Lines {
			if _, ok := products[line.ProductID]; !ok {
				return fmt.Errorf("ORD-01: unknown ordered SKU %s", line.ProductID)
			}
		}
		total, err := order.Total()
		if err != nil {
			return fmt.Errorf("ORD-01: order %s: %w", order.ID, err)
		}
		totals[order.ID] = total
	}
	payments, err := index(data.Payments, func(row Payment) string { return row.OrderID })
	if err != nil {
		return fmt.Errorf("PAY-01: %w", err)
	}
	history, err := data.newHistory(orders, payments)
	if err != nil {
		return err
	}
	for _, payment := range data.Payments {
		order, ok := orders[payment.OrderID]
		if !ok || payment.CapturedAt.Before(order.PlacedAt) || order.CancelledAt != nil {
			return fmt.Errorf("PAY-01: invalid capture time or order for %s", payment.OrderID)
		}
		if !payment.CapturedAmount.Equal(totals[order.ID]) {
			return fmt.Errorf("MONEY-01: capture differs from order %s", order.ID)
		}
	}
	for _, check := range []func() error{
		func() error { return history.validateShipments() },
		func() error { return history.validateReturns(products) },
		func() error { return data.validateRefunds(history, offers.coupons) },
		func() error { return data.validatePlacement(history, products, customers, totals) },
		func() error { return data.validateDiscounts(history, offers, products) },
		func() error { return data.validateReservations(history) },
	} {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}
