package shop

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func Seed() Dataset {
	var data Dataset
	random := rand.New(rand.NewPCG(20261204, 1))
	demoTime := time.Date(2026, 12, 4, 9, 30, 0, 0, time.UTC)
	for i := range 20 {
		id := fmt.Sprintf("cat-%03d", i)
		if i == 19 {
			id = "cat-empty"
		}
		data.Categories = append(data.Categories, Category{ID: id, Name: fmt.Sprintf("Category %02d", i+1)})
	}
	for i := range 25 {
		brand := Brand{ID: fmt.Sprintf("brand-%03d", i), Name: fmt.Sprintf("Brand %02d", i+1)}
		if i == 0 {
			brand = Brand{ID: "brand-demo", Name: "Demo Brand"}
		}
		data.Brands = append(data.Brands, brand)
	}
	for i := range 500 {
		id := fmt.Sprintf("sku-%04d", i)
		brand := data.Brands[i%len(data.Brands)]
		price := Money{Amount: fmt.Sprintf("%d.00", 50+random.IntN(950)), Currency: ShopCurrency}
		quantity := random.IntN(60)
		switch i {
		case 0:
			id, price.Amount = "sku-demo", "500.00"
		case 1:
			id, quantity = "sku-sold-out", 0
		case 2:
			id, quantity = "sku-in-stock", 7
		}
		data.Products = append(data.Products, Product{
			ID: id, CategoryID: data.Categories[i%19].ID, BrandID: brand.ID, BrandName: brand.Name,
			Name: fmt.Sprintf("Product %03d", i+1), Description: fmt.Sprintf("Synthetic catalog item %03d", i+1),
		})
		data.Prices = append(data.Prices, Price{ProductID: id, ListPrice: price})
		data.Stock = append(data.Stock, Stock{ProductID: id, AvailableQuantity: quantity})
	}
	for i := range 1000 {
		customer := Customer{ID: fmt.Sprintf("customer-%04d", i), DisplayName: fmt.Sprintf("Shopper %04d", i+1)}
		switch i {
		case 0:
			customer = Customer{ID: "customer-demo", DisplayName: "Demo Shopper"}
		case 1:
			customer.ID = "customer-tied-orders"
		case 999:
			customer.ID = "customer-no-orders"
		}
		data.Customers = append(data.Customers, customer)
		if i >= 600 {
			continue
		}
		lines := []Selection{}
		if i < 550 {
			product := data.Products[i%len(data.Products)]
			lines = append(lines, Selection{ProductID: product.ID, Quantity: 2})
		}
		data.Carts = append(data.Carts, Cart{CustomerID: customer.ID, Lines: lines})
	}
	for i := range 3000 {
		order := Order{
			ID: fmt.Sprintf("order-%04d", i), CustomerID: data.Customers[2+i%997].ID,
			PlacedAt: demoTime.Add(-time.Duration(i) * time.Minute),
		}
		for offset := range 3 {
			price := data.Prices[(i*3+offset)%len(data.Prices)]
			order.Lines = append(order.Lines, OrderLine{
				ProductID: price.ProductID, Quantity: 2 + random.IntN(4), UnitPrice: price.ListPrice,
			})
		}
		switch i {
		case 0:
			order = Order{ID: "order-demo", CustomerID: "customer-demo", PlacedAt: demoTime,
				Lines: []OrderLine{{ProductID: "sku-demo", Quantity: 2, UnitPrice: Money{Amount: "450.00", Currency: ShopCurrency}}}}
		case 1, 2, 3:
			order.ID = []string{"ord-a", "ord-b", "ord-c"}[i-1]
			order.CustomerID = "customer-tied-orders"
			order.PlacedAt = demoTime
			if i == 3 {
				order.PlacedAt = demoTime.Add(-30 * time.Minute)
			}
		}
		data.Orders = append(data.Orders, order)
		if i >= 2400 {
			continue
		}
		captured, err := order.Total()
		if err != nil {
			panic(err)
		}
		data.Payments = append(data.Payments, Payment{OrderID: order.ID, CapturedAt: order.PlacedAt, CapturedAmount: captured})
		if i >= 1800 {
			continue
		}
		if i < 300 {
			first, second := make([]Selection, 0, len(order.Lines)), make([]Selection, 0, len(order.Lines))
			for _, line := range order.Lines {
				first = append(first, Selection{ProductID: line.ProductID, Quantity: 1})
				second = append(second, Selection{ProductID: line.ProductID, Quantity: line.Quantity - 1})
			}
			delivered := order.PlacedAt.Add(72 * time.Hour)
			data.Shipments = append(data.Shipments,
				Shipment{OrderID: order.ID, ID: "shipment-a", Lines: first, DispatchedAt: order.PlacedAt.Add(time.Hour), DeliveredAt: &delivered},
				Shipment{OrderID: order.ID, ID: "shipment-b", Lines: second, DispatchedAt: order.PlacedAt.Add(25 * time.Hour)})
			continue
		}
		lines := make([]Selection, 0, len(order.Lines))
		for _, line := range order.Lines {
			lines = append(lines, Selection{ProductID: line.ProductID, Quantity: line.Quantity})
		}
		data.Shipments = append(data.Shipments, Shipment{OrderID: order.ID, ID: "shipment-a", Lines: lines, DispatchedAt: order.PlacedAt.Add(time.Hour)})
	}
	return data
}
