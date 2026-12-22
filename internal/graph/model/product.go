package model

type Product struct {
	ProductID   string
	CategoryID  string
	Name        string
	Description string
	BrandID     string
	BrandName   string
	ListPrice   *Money
	PriceLoaded bool
}
