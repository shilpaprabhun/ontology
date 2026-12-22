package mongostore

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/shilpaprabhun/ontology/internal/shop"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Store struct {
	client *mongo.Client
	db     *mongo.Database
}

func Open(uri, database string) (*Store, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri).
		SetTimeout(4 * time.Second).SetServerSelectionTimeout(4 * time.Second).
		SetMaxPoolSize(20).SetMaxConnIdleTime(time.Minute).
		SetDialer(&net.Dialer{Timeout: 4 * time.Second, KeepAlive: -1}).
		SetServerMonitoringMode("poll").SetHeartbeatInterval(15 * time.Minute))
	if err != nil {
		return nil, err
	}
	return &Store{client: client, db: client.Database(database)}, nil
}

func (s *Store) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx, nil)
}

func findOne[T any](ctx context.Context, collection *mongo.Collection, filter bson.D) (*T, error) {
	var result T
	err := collection.FindOne(ctx, filter).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func find[T any](ctx context.Context, collection *mongo.Collection, filter bson.D, settings *options.FindOptionsBuilder) ([]T, error) {
	cursor, err := collection.Find(ctx, filter, settings)
	if err != nil {
		return nil, err
	}
	var result []T
	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func key(field, value string) bson.D {
	return bson.D{{Key: field, Value: value}}
}

func asc(field string) bson.D {
	return bson.D{{Key: field, Value: 1}}
}

func after(filter bson.D, field, id string) bson.D {
	if id != "" {
		return append(filter, bson.E{Key: field, Value: bson.D{{Key: "$gt", Value: id}}})
	}
	return filter
}

func page(size int, sort bson.D) *options.FindOptionsBuilder {
	return options.Find().SetLimit(int64(size)).SetSort(sort)
}

func (s *Store) Categories(ctx context.Context, size int, afterID string) ([]shop.Category, error) {
	return find[shop.Category](ctx, s.db.Collection("categories"), after(bson.D{}, "categoryId", afterID), page(size, asc("categoryId")))
}

func (s *Store) Category(ctx context.Context, id string) (*shop.Category, error) {
	return findOne[shop.Category](ctx, s.db.Collection("categories"), key("categoryId", id))
}

func (s *Store) Brand(ctx context.Context, id string) (*shop.Brand, error) {
	return findOne[shop.Brand](ctx, s.db.Collection("brands"), key("brandId", id))
}

func (s *Store) CategoryProducts(ctx context.Context, categoryID string, size int, afterID string) ([]shop.Product, error) {
	return find[shop.Product](ctx, s.db.Collection("products"), after(key("categoryId", categoryID), "productId", afterID), page(size, asc("productId")))
}

func (s *Store) Product(ctx context.Context, id string) (*shop.Product, error) {
	return findOne[shop.Product](ctx, s.db.Collection("products"), key("productId", id))
}

func (s *Store) Prices(ctx context.Context, ids []string) (map[string]shop.Money, error) {
	result := make(map[string]shop.Money, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	prices, err := find[shop.Price](ctx, s.db.Collection("prices"),
		bson.D{{Key: "productId", Value: bson.D{{Key: "$in", Value: ids}}}}, options.Find())
	if err != nil {
		return nil, err
	}
	for _, price := range prices {
		result[price.ProductID] = price.ListPrice
	}
	return result, nil
}

func (s *Store) Stock(ctx context.Context, id string) (*shop.Stock, error) {
	return findOne[shop.Stock](ctx, s.db.Collection("stock"), key("productId", id))
}

func (s *Store) Customer(ctx context.Context, id string) (*shop.Customer, error) {
	return findOne[shop.Customer](ctx, s.db.Collection("customers"), key("customerId", id))
}

func (s *Store) CustomerOrders(ctx context.Context, customerID string, size int, afterTime time.Time, afterID string) ([]shop.Order, error) {
	filter := key("customerId", customerID)
	if afterID != "" {
		filter = append(filter, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "placedAt", Value: bson.D{{Key: "$lt", Value: afterTime}}}},
			bson.D{{Key: "placedAt", Value: afterTime}, {Key: "orderId", Value: bson.D{{Key: "$lt", Value: afterID}}}},
		}})
	}
	return find[shop.Order](ctx, s.db.Collection("orders"), filter, page(size, bson.D{
		{Key: "placedAt", Value: -1}, {Key: "orderId", Value: -1},
	}))
}

func (s *Store) Cart(ctx context.Context, id string) (*shop.Cart, error) {
	return findOne[shop.Cart](ctx, s.db.Collection("carts"), key("customerId", id))
}

func (s *Store) Order(ctx context.Context, id string) (*shop.Order, error) {
	return findOne[shop.Order](ctx, s.db.Collection("orders"), key("orderId", id))
}

func (s *Store) Payment(ctx context.Context, id string) (*shop.Payment, error) {
	return findOne[shop.Payment](ctx, s.db.Collection("payments"), key("orderId", id))
}

func (s *Store) OrderShipments(ctx context.Context, orderID string, size int, afterID string) ([]shop.Shipment, error) {
	return find[shop.Shipment](ctx, s.db.Collection("shipments"), after(key("orderId", orderID), "shipmentId", afterID), page(size, asc("shipmentId")))
}
