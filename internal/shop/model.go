package shop

import "time"

type Category struct {
	ID   string `bson:"categoryId"`
	Name string
}

type Brand struct {
	ID   string `bson:"brandId"`
	Name string
}

type Product struct {
	ID          string `bson:"productId"`
	CategoryID  string `bson:"categoryId"`
	Name        string
	Description string
	BrandID     string `bson:"brandId"`
	BrandName   string `bson:"brandName"`
}

type Price struct {
	ProductID string `bson:"productId"`
	ListPrice Money  `bson:"listPrice"`
}

type Customer struct {
	ID          string `bson:"customerId"`
	DisplayName string `bson:"displayName"`
}

type Selection struct {
	ProductID string `bson:"productId"`
	Quantity  int
}

type Cart struct {
	CustomerID string `bson:"customerId"`
	Lines      []Selection
}

type OrderLine struct {
	ProductID string `bson:"productId"`
	Quantity  int
	UnitPrice Money `bson:"unitPrice"`
}

type Order struct {
	ID         string    `bson:"orderId"`
	CustomerID string    `bson:"customerId"`
	PlacedAt   time.Time `bson:"placedAt"`
	Lines      []OrderLine
}

type Stock struct {
	ProductID         string `bson:"productId"`
	AvailableQuantity int    `bson:"availableQuantity"`
}

type Payment struct {
	OrderID        string    `bson:"orderId"`
	CapturedAmount Money     `bson:"capturedAmount"`
	CapturedAt     time.Time `bson:"capturedAt"`
}

type Shipment struct {
	OrderID      string `bson:"orderId"`
	ID           string `bson:"shipmentId"`
	Lines        []Selection
	DispatchedAt time.Time  `bson:"dispatchedAt"`
	DeliveredAt  *time.Time `bson:"deliveredAt,omitempty"`
}

type Dataset struct {
	Categories []Category
	Brands     []Brand
	Products   []Product
	Prices     []Price
	Customers  []Customer
	Carts      []Cart
	Orders     []Order
	Stock      []Stock
	Payments   []Payment
	Shipments  []Shipment
}
