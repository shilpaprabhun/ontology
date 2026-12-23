package mongostore

import (
	"context"
	"fmt"

	"github.com/shilpaprabhun/ontology/internal/shop"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func load[T any](ctx context.Context, collection *mongo.Collection, data []T, filter func(T) bson.D, replace bool) error {
	const batchSize = 500
	for start := 0; start < len(data); start += batchSize {
		end := min(start+batchSize, len(data))
		writes := make([]mongo.WriteModel, 0, end-start)
		for _, value := range data[start:end] {
			writes = append(writes, mongo.NewReplaceOneModel().SetFilter(filter(value)).SetReplacement(value).SetUpsert(true))
		}
		if _, err := collection.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(false)); err != nil {
			return fmt.Errorf("seed %s: %w", collection.Name(), err)
		}
	}
	if !replace {
		return nil
	}
	others := bson.D{}
	if len(data) > 0 {
		keep := make(bson.A, 0, len(data))
		for _, value := range data {
			keep = append(keep, filter(value))
		}
		others = bson.D{{Key: "$nor", Value: keep}}
	}
	if _, err := collection.DeleteMany(ctx, others); err != nil {
		return fmt.Errorf("remove other %s: %w", collection.Name(), err)
	}
	return nil
}

func shipmentKey(row shop.Shipment) bson.D {
	return bson.D{{Key: "orderId", Value: row.OrderID}, {Key: "shipmentId", Value: row.ID}}
}

// Seed writes the dataset and leaves any other records in place.
func (s *Store) Seed(ctx context.Context, data shop.Dataset) error {
	return s.seed(ctx, data, false)
}

// Reseed writes the dataset and deletes every other record in its collections.
func (s *Store) Reseed(ctx context.Context, data shop.Dataset) error {
	return s.seed(ctx, data, true)
}

func (s *Store) seed(ctx context.Context, data shop.Dataset, replace bool) error {
	if err := data.Validate(); err != nil {
		return err
	}
	steps := []func() error{
		func() error {
			return load(ctx, s.db.Collection("returnPolicies"), data.ReturnPolicies, func(row shop.ReturnPolicy) bson.D { return key("returnPolicyId", row.ID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("serviceAreas"), data.ServiceAreas, func(row shop.ServiceArea) bson.D { return key("postalCode", row.PostalCode) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("categories"), data.Categories, func(row shop.Category) bson.D { return key("categoryId", row.ID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("brands"), data.Brands, func(row shop.Brand) bson.D { return key("brandId", row.ID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("customers"), data.Customers, func(row shop.Customer) bson.D { return key("customerId", row.ID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("products"), data.Products, func(row shop.Product) bson.D { return key("productId", row.ID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("prices"), data.Prices, func(row shop.Price) bson.D { return key("productId", row.ProductID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("stock"), data.Stock, func(row shop.Stock) bson.D { return key("productId", row.ProductID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("promotions"), data.Promotions, func(row shop.Promotion) bson.D { return key("promotionId", row.ID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("coupons"), data.Coupons, func(row shop.Coupon) bson.D { return key("couponCode", row.Code) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("carts"), data.Carts, func(row shop.Cart) bson.D { return key("customerId", row.CustomerID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("orders"), data.Orders, func(row shop.Order) bson.D { return key("orderId", row.ID) }, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("payments"), data.Payments, func(row shop.Payment) bson.D { return key("orderId", row.OrderID) }, replace)
		},
		func() error { return load(ctx, s.db.Collection("shipments"), data.Shipments, shipmentKey, replace) },
		func() error {
			return load(ctx, s.db.Collection("returns"), data.Returns, func(row shop.Return) bson.D {
				return bson.D{{Key: "orderId", Value: row.OrderID}, {Key: "returnId", Value: row.ID}}
			}, replace)
		},
		func() error {
			return load(ctx, s.db.Collection("refunds"), data.Refunds, func(row shop.Refund) bson.D {
				return bson.D{{Key: "orderId", Value: row.OrderID}, {Key: "returnId", Value: row.ReturnID}}
			}, replace)
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return s.CheckSeed(ctx, data)
}

func readBack[T any](ctx context.Context, collection *mongo.Collection, expected []T) ([]T, error) {
	rows, err := find[T](ctx, collection, bson.D{}, options.Find().SetLimit(int64(len(expected)+1)))
	if err != nil {
		return nil, fmt.Errorf("read back %s: %w", collection.Name(), err)
	}
	if len(rows) != len(expected) {
		return nil, fmt.Errorf("%s: read back %d records, expected %d", collection.Name(), len(rows), len(expected))
	}
	written := make(map[string]int, len(expected))
	for _, row := range expected {
		raw, err := bson.Marshal(row)
		if err != nil {
			return nil, err
		}
		written[string(raw)]++
	}
	for _, row := range rows {
		raw, err := bson.Marshal(row)
		if err != nil {
			return nil, err
		}
		written[string(raw)]--
		if written[string(raw)] < 0 {
			return nil, fmt.Errorf("%s: stored record differs from the deterministic seed", collection.Name())
		}
	}
	return rows, nil
}

func (s *Store) CheckSeed(ctx context.Context, expected shop.Dataset) error {
	var data shop.Dataset
	var err error
	if data.ReturnPolicies, err = readBack[shop.ReturnPolicy](ctx, s.db.Collection("returnPolicies"), expected.ReturnPolicies); err != nil {
		return err
	}
	if data.ServiceAreas, err = readBack[shop.ServiceArea](ctx, s.db.Collection("serviceAreas"), expected.ServiceAreas); err != nil {
		return err
	}
	if data.Promotions, err = readBack[shop.Promotion](ctx, s.db.Collection("promotions"), expected.Promotions); err != nil {
		return err
	}
	if data.Coupons, err = readBack[shop.Coupon](ctx, s.db.Collection("coupons"), expected.Coupons); err != nil {
		return err
	}
	if data.Returns, err = readBack[shop.Return](ctx, s.db.Collection("returns"), expected.Returns); err != nil {
		return err
	}
	if data.Refunds, err = readBack[shop.Refund](ctx, s.db.Collection("refunds"), expected.Refunds); err != nil {
		return err
	}
	if data.Categories, err = readBack[shop.Category](ctx, s.db.Collection("categories"), expected.Categories); err != nil {
		return err
	}
	if data.Brands, err = readBack[shop.Brand](ctx, s.db.Collection("brands"), expected.Brands); err != nil {
		return err
	}
	if data.Customers, err = readBack[shop.Customer](ctx, s.db.Collection("customers"), expected.Customers); err != nil {
		return err
	}
	if data.Products, err = readBack[shop.Product](ctx, s.db.Collection("products"), expected.Products); err != nil {
		return err
	}
	if data.Prices, err = readBack[shop.Price](ctx, s.db.Collection("prices"), expected.Prices); err != nil {
		return err
	}
	if data.Stock, err = readBack[shop.Stock](ctx, s.db.Collection("stock"), expected.Stock); err != nil {
		return err
	}
	if data.Carts, err = readBack[shop.Cart](ctx, s.db.Collection("carts"), expected.Carts); err != nil {
		return err
	}
	if data.Orders, err = readBack[shop.Order](ctx, s.db.Collection("orders"), expected.Orders); err != nil {
		return err
	}
	if data.Payments, err = readBack[shop.Payment](ctx, s.db.Collection("payments"), expected.Payments); err != nil {
		return err
	}
	if data.Shipments, err = readBack[shop.Shipment](ctx, s.db.Collection("shipments"), expected.Shipments); err != nil {
		return err
	}
	return data.Validate()
}
