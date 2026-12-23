package shop

import "time"

type PaymentMethod string

const (
	Prepaid        PaymentMethod = "PREPAID"
	CashOnDelivery PaymentMethod = "CASH_ON_DELIVERY"
)

type Tier string

const (
	Silver   Tier = "SILVER"
	Gold     Tier = "GOLD"
	Platinum Tier = "PLATINUM"
)

type TargetType string

const (
	TargetProduct  TargetType = "PRODUCT"
	TargetCategory TargetType = "CATEGORY"
	TargetBrand    TargetType = "BRAND"
)

type Resolution string

const (
	ForRefund   Resolution = "REFUND"
	ForExchange Resolution = "EXCHANGE"
)

type ReturnReason string

const (
	Unwanted  ReturnReason = "UNWANTED"
	Damaged   ReturnReason = "DAMAGED"
	WrongItem ReturnReason = "WRONG_ITEM"
)

type ItemCondition string

const (
	Unopened ItemCondition = "UNOPENED"
	Opened   ItemCondition = "OPENED"
)

type ReturnPolicy struct {
	ID         string `bson:"returnPolicyId" json:"returnPolicyId"`
	Name       string `json:"name"`
	WindowDays int    `bson:"windowDays" json:"windowDays"`
}

type Category struct {
	ID             string `bson:"categoryId" json:"categoryId"`
	Name           string `json:"name"`
	Active         bool   `json:"active"`
	ParentID       string `bson:"parentCategoryId,omitempty" json:"parentCategoryId,omitempty"`
	ReturnPolicyID string `bson:"returnPolicyId,omitempty" json:"returnPolicyId,omitempty"`
}

type Brand struct {
	ID     string `bson:"brandId" json:"brandId"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type Product struct {
	ID                    string `bson:"productId" json:"productId"`
	CategoryID            string `bson:"categoryId" json:"categoryId"`
	Name                  string `json:"name"`
	Description           string `json:"description"`
	BrandID               string `bson:"brandId" json:"brandId"`
	BrandName             string `bson:"brandName" json:"brandName"`
	Active                bool   `json:"active"`
	Hygiene               bool   `json:"hygiene"`
	FinalSale             bool   `bson:"finalSale" json:"finalSale"`
	CashOnDeliveryAllowed bool   `bson:"cashOnDeliveryAllowed" json:"cashOnDeliveryAllowed"`
	MinimumAge            *int   `bson:"minimumAge,omitempty" json:"minimumAge,omitempty"`
	PurchaseLimit         *int   `bson:"purchaseLimit,omitempty" json:"purchaseLimit,omitempty"`
}

type Price struct {
	ProductID string `bson:"productId" json:"productId"`
	ListPrice Money  `bson:"listPrice" json:"listPrice"`
}

type Customer struct {
	ID                 string `bson:"customerId" json:"customerId"`
	DisplayName        string `bson:"displayName" json:"displayName"`
	VerifiedMinimumAge *int   `bson:"verifiedMinimumAge,omitempty" json:"verifiedMinimumAge,omitempty"`
}

type Selection struct {
	ProductID string `bson:"productId" json:"productId"`
	Quantity  int    `json:"quantity"`
}

type Cart struct {
	CustomerID string      `bson:"customerId" json:"customerId"`
	Lines      []Selection `json:"lines"`
	CouponCode string      `bson:"couponCode,omitempty" json:"couponCode,omitempty"`
}

type Promotion struct {
	ID         string     `bson:"promotionId" json:"promotionId"`
	TargetType TargetType `bson:"targetType" json:"targetType"`
	TargetID   string     `bson:"targetId" json:"targetId"`
	PercentOff *int       `bson:"percentOff,omitempty" json:"percentOff,omitempty"`
	AmountOff  *Money     `bson:"amountOff,omitempty" json:"amountOff,omitempty"`
	StartsAt   time.Time  `bson:"startsAt" json:"startsAt"`
	EndsAt     time.Time  `bson:"endsAt" json:"endsAt"`
}

type Coupon struct {
	Code             string    `bson:"couponCode" json:"couponCode"`
	PercentOff       *int      `bson:"percentOff,omitempty" json:"percentOff,omitempty"`
	AmountOff        *Money    `bson:"amountOff,omitempty" json:"amountOff,omitempty"`
	MinimumSpend     Money     `bson:"minimumSpend" json:"minimumSpend"`
	StartsAt         time.Time `bson:"startsAt" json:"startsAt"`
	EndsAt           time.Time `bson:"endsAt" json:"endsAt"`
	CategoryIDs      []string  `bson:"categoryIds" json:"categoryIds"`
	BrandIDs         []string  `bson:"brandIds" json:"brandIds"`
	Tiers            []Tier    `json:"tiers"`
	UsageLimit       *int      `bson:"usageLimit,omitempty" json:"usageLimit,omitempty"`
	PerCustomerLimit *int      `bson:"perCustomerLimit,omitempty" json:"perCustomerLimit,omitempty"`
}

type OrderLine struct {
	ProductID        string `bson:"productId" json:"productId"`
	Quantity         int    `json:"quantity"`
	UnitPrice        Money  `bson:"unitPrice" json:"unitPrice"`
	ProductDiscount  Money  `bson:"productDiscount" json:"productDiscount"`
	CouponDiscount   Money  `bson:"couponDiscount" json:"couponDiscount"`
	ReturnWindowDays int    `bson:"returnWindowDays" json:"returnWindowDays"`
	PromotionID      string `bson:"promotionId,omitempty" json:"promotionId,omitempty"`
}

type Order struct {
	ID                 string        `bson:"orderId" json:"orderId"`
	CustomerID         string        `bson:"customerId" json:"customerId"`
	PlacedAt           time.Time     `bson:"placedAt" json:"placedAt"`
	Lines              []OrderLine   `json:"lines"`
	PaymentMethod      PaymentMethod `bson:"paymentMethod" json:"paymentMethod"`
	DeliveryPostalCode string        `bson:"deliveryPostalCode" json:"deliveryPostalCode"`
	ShippingCharge     Money         `bson:"shippingCharge" json:"shippingCharge"`
	CouponCode         string        `bson:"couponCode,omitempty" json:"couponCode,omitempty"`
	CancelledAt        *time.Time    `bson:"cancelledAt,omitempty" json:"cancelledAt,omitempty"`
}

type Stock struct {
	ProductID         string `bson:"productId" json:"productId"`
	OnHandQuantity    int    `bson:"onHandQuantity" json:"onHandQuantity"`
	SafetyStock       int    `bson:"safetyStock" json:"safetyStock"`
	AvailableQuantity int    `bson:"availableQuantity" json:"availableQuantity"`
}

type Payment struct {
	OrderID        string    `bson:"orderId" json:"orderId"`
	CapturedAmount Money     `bson:"capturedAmount" json:"capturedAmount"`
	CapturedAt     time.Time `bson:"capturedAt" json:"capturedAt"`
}

type Shipment struct {
	OrderID                string      `bson:"orderId" json:"orderId"`
	ID                     string      `bson:"shipmentId" json:"shipmentId"`
	Lines                  []Selection `json:"lines"`
	DispatchedAt           time.Time   `bson:"dispatchedAt" json:"dispatchedAt"`
	DeliveredAt            *time.Time  `bson:"deliveredAt,omitempty" json:"deliveredAt,omitempty"`
	RefusedAt              *time.Time  `bson:"refusedAt,omitempty" json:"refusedAt,omitempty"`
	ReplacementForReturnID string      `bson:"replacementForReturnId,omitempty" json:"replacementForReturnId,omitempty"`
}

type ServiceArea struct {
	PostalCode     string `bson:"postalCode" json:"postalCode"`
	CashOnDelivery bool   `bson:"cashOnDelivery" json:"cashOnDelivery"`
}

type ReturnLine struct {
	ShipmentID string        `bson:"shipmentId" json:"shipmentId"`
	ProductID  string        `bson:"productId" json:"productId"`
	Quantity   int           `json:"quantity"`
	Reason     ReturnReason  `json:"reason"`
	Condition  ItemCondition `json:"condition"`
}

type Return struct {
	OrderID     string       `bson:"orderId" json:"orderId"`
	ID          string       `bson:"returnId" json:"returnId"`
	Resolution  Resolution   `json:"resolution"`
	RequestedAt time.Time    `bson:"requestedAt" json:"requestedAt"`
	Lines       []ReturnLine `json:"lines"`
}

type Refund struct {
	OrderID        string    `bson:"orderId" json:"orderId"`
	ReturnID       string    `bson:"returnId" json:"returnId"`
	ItemAmount     Money     `bson:"itemAmount" json:"itemAmount"`
	ShippingAmount Money     `bson:"shippingAmount" json:"shippingAmount"`
	RefundedAt     time.Time `bson:"refundedAt" json:"refundedAt"`
}

type Dataset struct {
	Categories     []Category
	Brands         []Brand
	Products       []Product
	Prices         []Price
	Customers      []Customer
	Carts          []Cart
	Orders         []Order
	Stock          []Stock
	Payments       []Payment
	Shipments      []Shipment
	ReturnPolicies []ReturnPolicy
	Promotions     []Promotion
	Coupons        []Coupon
	ServiceAreas   []ServiceArea
	Returns        []Return
	Refunds        []Refund
}
