package mongostore

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func object(required []string, properties bson.M) bson.M {
	return bson.M{"bsonType": "object", "required": required, "properties": properties}
}

func field(kind string) bson.M {
	return bson.M{"bsonType": kind}
}

func integer(minimum int) bson.M {
	return bson.M{"bsonType": []string{"int", "long"}, "minimum": minimum}
}

func array(minimum int, item bson.M) bson.M {
	return bson.M{"bsonType": "array", "minItems": minimum, "items": item}
}

func unique(keys bson.D) mongo.IndexModel {
	return mongo.IndexModel{Keys: keys, Options: options.Index().SetUnique(true)}
}

func (s *Store) Initialize(ctx context.Context) error {
	stringType, dateType := field("string"), field("date")
	money := object([]string{"amount", "currency"}, bson.M{"amount": stringType, "currency": stringType})
	selection := object([]string{"productId", "quantity"}, bson.M{"productId": stringType, "quantity": integer(1)})
	orderLine := object([]string{"productId", "quantity", "unitPrice"}, bson.M{
		"productId": stringType, "quantity": integer(1), "unitPrice": money,
	})

	collections := []struct {
		name    string
		schema  bson.M
		indexes []mongo.IndexModel
	}{
		{"categories", object([]string{"categoryId", "name"}, bson.M{"categoryId": stringType, "name": stringType}),
			[]mongo.IndexModel{unique(asc("categoryId"))}},
		{"brands", object([]string{"brandId", "name"}, bson.M{"brandId": stringType, "name": stringType}),
			[]mongo.IndexModel{unique(asc("brandId"))}},
		{"products", object([]string{"productId", "categoryId", "name", "description", "brandId", "brandName"}, bson.M{
			"productId": stringType, "categoryId": stringType, "name": stringType,
			"description": bson.M{"bsonType": "string", "pattern": "\\S"},
			"brandId":     stringType, "brandName": bson.M{"bsonType": "string", "pattern": "\\S"},
		}), []mongo.IndexModel{unique(asc("productId")), {Keys: bson.D{{Key: "categoryId", Value: 1}, {Key: "productId", Value: 1}}}}},
		{"prices", object([]string{"productId", "listPrice"}, bson.M{"productId": stringType, "listPrice": money}),
			[]mongo.IndexModel{unique(asc("productId"))}},
		{"stock", object([]string{"productId", "availableQuantity"}, bson.M{"productId": stringType, "availableQuantity": integer(0)}),
			[]mongo.IndexModel{unique(asc("productId"))}},
		{"customers", object([]string{"customerId", "displayName"}, bson.M{"customerId": stringType, "displayName": stringType}),
			[]mongo.IndexModel{unique(asc("customerId"))}},
		{"carts", object([]string{"customerId", "lines"}, bson.M{"customerId": stringType, "lines": array(0, selection)}),
			[]mongo.IndexModel{unique(asc("customerId"))}},
		{"orders", object([]string{"orderId", "customerId", "placedAt", "lines"}, bson.M{
			"orderId": stringType, "customerId": stringType, "placedAt": dateType, "lines": array(1, orderLine),
		}), []mongo.IndexModel{unique(asc("orderId")), {Keys: bson.D{
			{Key: "customerId", Value: 1}, {Key: "placedAt", Value: -1}, {Key: "orderId", Value: -1},
		}}}},
		{"payments", object([]string{"orderId", "capturedAmount", "capturedAt"}, bson.M{
			"orderId": stringType, "capturedAmount": money, "capturedAt": dateType,
		}), []mongo.IndexModel{unique(asc("orderId"))}},
		{"shipments", object([]string{"orderId", "shipmentId", "lines", "dispatchedAt"}, bson.M{
			"orderId": stringType, "shipmentId": stringType, "lines": array(1, selection),
			"dispatchedAt": dateType, "deliveredAt": dateType,
		}), []mongo.IndexModel{unique(bson.D{{Key: "orderId", Value: 1}, {Key: "shipmentId", Value: 1}})}},
	}
	for _, collection := range collections {
		validator := bson.M{"$jsonSchema": collection.schema}
		err := s.db.CreateCollection(ctx, collection.name, options.CreateCollection().SetValidator(validator))
		var commandError mongo.CommandError
		if errors.As(err, &commandError) && commandError.Code == 48 {
			err = s.db.RunCommand(ctx, bson.D{{Key: "collMod", Value: collection.name},
				{Key: "validator", Value: validator}}).Err()
		}
		if err != nil {
			return fmt.Errorf("initialize %s: %w", collection.name, err)
		}
		if _, err := s.db.Collection(collection.name).Indexes().CreateMany(ctx, collection.indexes); err != nil {
			return fmt.Errorf("index %s: %w", collection.name, err)
		}
	}
	return nil
}

func (s *Store) Provision(ctx context.Context, readerPassword, initializerPassword, seedPassword string) error {
	users := []struct {
		name, password string
		roles          []string
	}{
		{"parcel_api", readerPassword, []string{"read"}},
		{"parcel_init", initializerPassword, []string{"readWrite", "dbAdmin"}},
		{"parcel_seed", seedPassword, []string{"readWrite"}},
	}
	for _, user := range users {
		command := bson.D{{Key: "createUser", Value: user.name}, {Key: "pwd", Value: user.password}, {Key: "roles", Value: user.roles}}
		err := s.db.RunCommand(ctx, command).Err()
		var commandError mongo.CommandError
		if errors.As(err, &commandError) && commandError.Code == 51003 {
			command[0].Key = "updateUser"
			err = s.db.RunCommand(ctx, command).Err()
		}
		if err != nil {
			return fmt.Errorf("provision %s: %w", user.name, err)
		}
	}
	return nil
}
