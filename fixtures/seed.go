// Package fixtures provides the reviewed seed dataset stored in seed-data.
package fixtures

import (
	"embed"
	"encoding/json"
	"fmt"

	"github.com/shilpaprabhun/ontology/internal/shop"
)

//go:embed seed-data/*.json
var files embed.FS

// Seed reads the dataset. Each file holds the records of one collection.
func Seed() (shop.Dataset, error) {
	var data shop.Dataset
	collections := []struct {
		name string
		rows any
	}{
		{"return-policies", &data.ReturnPolicies},
		{"categories", &data.Categories},
		{"brands", &data.Brands},
		{"products", &data.Products},
		{"prices", &data.Prices},
		{"stock", &data.Stock},
		{"service-areas", &data.ServiceAreas},
		{"customers", &data.Customers},
		{"promotions", &data.Promotions},
		{"coupons", &data.Coupons},
		{"carts", &data.Carts},
		{"orders", &data.Orders},
		{"payments", &data.Payments},
		{"shipments", &data.Shipments},
		{"returns", &data.Returns},
		{"refunds", &data.Refunds},
	}
	for _, collection := range collections {
		file, err := files.Open("seed-data/" + collection.name + ".json")
		if err != nil {
			return shop.Dataset{}, err
		}
		decoder := json.NewDecoder(file)
		decoder.DisallowUnknownFields()
		err = decoder.Decode(collection.rows)
		_ = file.Close()
		if err != nil {
			return shop.Dataset{}, fmt.Errorf("read seed %s: %w", collection.name, err)
		}
	}
	return data, nil
}
