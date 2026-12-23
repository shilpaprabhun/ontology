package shop

import "time"

type Category struct {
	ID   string `bson:"categoryId" json:"categoryId"`
	Name string `json:"name"`
}

type Brand struct {
	ID   string `bson:"brandId" json:"brandId"`
	Name string `json:"name"`
}

type Product struct {
	ID          string `bson:"productId" json:"productId"`
	CategoryID  string `bson:"categoryId" json:"categoryId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	BrandID     string `bson:"brandId" json:"brandId"`
	BrandName   string `bson:"brandName" json:"brandName"`
}

type Price struct {
	ProductID string `bson:"productId" json:"productId"`
	ListPrice Money  `bson:"listPrice" json:"listPrice"`
}

type Customer struct {
	ID          string `bson:"customerId" json:"customerId"`
	DisplayName string `bson:"displayName" json:"displayName"`
}

type Selection struct {
	ProductID string `bson:"productId" json:"productId"`
	Quantity  int    `json:"quantity"`
}

type Cart struct {
	CustomerID string      `bson:"customerId" json:"customerId"`
	Lines      []Selection `json:"lines"`
}

type OrderLine struct {
	ProductID string `bson:"productId" json:"productId"`
	Quantity  int    `json:"quantity"`
	UnitPrice Money  `bson:"unitPrice" json:"unitPrice"`
}

type Order struct {
	ID         string      `bson:"orderId" json:"orderId"`
	CustomerID string      `bson:"customerId" json:"customerId"`
	PlacedAt   time.Time   `bson:"placedAt" json:"placedAt"`
	Lines      []OrderLine `json:"lines"`
}

type Stock struct {
	ProductID         string `bson:"productId" json:"productId"`
	AvailableQuantity int    `bson:"availableQuantity" json:"availableQuantity"`
}

type Payment struct {
	OrderID        string    `bson:"orderId" json:"orderId"`
	CapturedAmount Money     `bson:"capturedAmount" json:"capturedAmount"`
	CapturedAt     time.Time `bson:"capturedAt" json:"capturedAt"`
}

type Shipment struct {
	OrderID      string      `bson:"orderId" json:"orderId"`
	ID           string      `bson:"shipmentId" json:"shipmentId"`
	Lines        []Selection `json:"lines"`
	DispatchedAt time.Time   `bson:"dispatchedAt" json:"dispatchedAt"`
	DeliveredAt  *time.Time  `bson:"deliveredAt,omitempty" json:"deliveredAt,omitempty"`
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
