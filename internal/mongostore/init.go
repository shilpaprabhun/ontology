package mongostore

import (
	"context"
	"errors"
	"fmt"

	"github.com/shilpaprabhun/ontology/internal/shop"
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

func oneOf[T ~string](values ...T) bson.M {
	return bson.M{"bsonType": "string", "enum": values}
}

func unique(keys bson.D) mongo.IndexModel {
	return mongo.IndexModel{Keys: keys, Options: options.Index().SetUnique(true)}
}

func (s *Store) Initialize(ctx context.Context) error {
	stringType, dateType, boolType := field("string"), field("date"), field("bool")
	strings := array(0, stringType)
	money := object([]string{"amount", "currency"}, bson.M{"amount": stringType, "currency": stringType})
	selection := object([]string{"productId", "quantity"}, bson.M{"productId": stringType, "quantity": integer(1)})
	orderLine := object([]string{"productId", "quantity", "unitPrice", "productDiscount", "couponDiscount", "returnWindowDays"}, bson.M{
		"productId": stringType, "quantity": integer(1), "unitPrice": money, "productDiscount": money,
		"couponDiscount": money, "returnWindowDays": integer(0), "promotionId": stringType,
	})
	returnLine := object([]string{"shipmentId", "productId", "quantity", "reason", "condition"}, bson.M{
		"shipmentId": stringType, "productId": stringType, "quantity": integer(1),
		"reason": oneOf(shop.Unwanted, shop.Damaged, shop.WrongItem), "condition": oneOf(shop.Unopened, shop.Opened),
	})
	percent := bson.M{"bsonType": []string{"int", "long"}, "minimum": 1, "maximum": 100}
	// A promotion or coupon sets exactly one of percentOff and amountOff.
	discount := func(schema bson.M) bson.M {
		schema["oneOf"] = bson.A{bson.M{"required": []string{"percentOff"}}, bson.M{"required": []string{"amountOff"}}}
		return schema
	}

	collections := []struct {
		name    string
		schema  bson.M
		indexes []mongo.IndexModel
	}{
		{"returnPolicies", object([]string{"returnPolicyId", "name", "windowDays"}, bson.M{
			"returnPolicyId": stringType, "name": stringType, "windowDays": integer(0),
		}), []mongo.IndexModel{unique(asc("returnPolicyId"))}},
		{"serviceAreas", object([]string{"postalCode", "cashOnDelivery"}, bson.M{
			"postalCode": bson.M{"bsonType": "string", "pattern": "^[1-9][0-9]{5}$"}, "cashOnDelivery": boolType,
		}), []mongo.IndexModel{unique(asc("postalCode"))}},
		{"promotions", discount(object([]string{"promotionId", "targetType", "targetId", "startsAt", "endsAt"}, bson.M{
			"promotionId": stringType, "targetType": oneOf(shop.TargetProduct, shop.TargetCategory, shop.TargetBrand),
			"targetId": stringType, "percentOff": percent, "amountOff": money, "startsAt": dateType, "endsAt": dateType,
		})), []mongo.IndexModel{unique(asc("promotionId"))}},
		{"coupons", discount(object([]string{"couponCode", "minimumSpend", "startsAt", "endsAt", "categoryIds", "brandIds", "tiers"}, bson.M{
			"couponCode": stringType, "percentOff": percent, "amountOff": money, "minimumSpend": money,
			"startsAt": dateType, "endsAt": dateType, "categoryIds": strings, "brandIds": strings,
			"tiers": array(0, oneOf(shop.Silver, shop.Gold, shop.Platinum)), "usageLimit": integer(1), "perCustomerLimit": integer(1),
		})), []mongo.IndexModel{unique(asc("couponCode"))}},
		{"returns", object([]string{"orderId", "returnId", "resolution", "requestedAt", "lines"}, bson.M{
			"orderId": stringType, "returnId": stringType, "resolution": oneOf(shop.ForRefund, shop.ForExchange),
			"requestedAt": dateType, "lines": array(1, returnLine),
		}), []mongo.IndexModel{unique(bson.D{{Key: "orderId", Value: 1}, {Key: "returnId", Value: 1}})}},
		{"refunds", object([]string{"orderId", "returnId", "itemAmount", "shippingAmount", "refundedAt"}, bson.M{
			"orderId": stringType, "returnId": stringType, "itemAmount": money, "shippingAmount": money, "refundedAt": dateType,
		}), []mongo.IndexModel{unique(bson.D{{Key: "orderId", Value: 1}, {Key: "returnId", Value: 1}})}},
		{"categories", object([]string{"categoryId", "name", "active"}, bson.M{"categoryId": stringType, "name": stringType,
			"active": boolType, "parentCategoryId": stringType, "returnPolicyId": stringType}),
			[]mongo.IndexModel{unique(asc("categoryId"))}},
		{"brands", object([]string{"brandId", "name", "active"}, bson.M{"brandId": stringType, "name": stringType, "active": boolType}),
			[]mongo.IndexModel{unique(asc("brandId"))}},
		{"products", object([]string{"productId", "categoryId", "name", "description", "brandId", "brandName",
			"active", "hygiene", "finalSale", "cashOnDeliveryAllowed"}, bson.M{
			"productId": stringType, "categoryId": stringType, "name": stringType,
			"description": bson.M{"bsonType": "string", "pattern": "\\S"},
			"brandId":     stringType, "brandName": bson.M{"bsonType": "string", "pattern": "\\S"},
			"active": boolType, "hygiene": boolType, "finalSale": boolType, "cashOnDeliveryAllowed": boolType,
			"minimumAge": integer(1), "purchaseLimit": integer(1),
		}), []mongo.IndexModel{unique(asc("productId")), {Keys: bson.D{{Key: "categoryId", Value: 1}, {Key: "productId", Value: 1}}}}},
		{"prices", object([]string{"productId", "listPrice"}, bson.M{"productId": stringType, "listPrice": money}),
			[]mongo.IndexModel{unique(asc("productId"))}},
		{"stock", object([]string{"productId", "onHandQuantity", "safetyStock", "availableQuantity"}, bson.M{"productId": stringType,
			"onHandQuantity": integer(0), "safetyStock": integer(0), "availableQuantity": integer(0)}),
			[]mongo.IndexModel{unique(asc("productId"))}},
		{"customers", object([]string{"customerId", "displayName"}, bson.M{"customerId": stringType, "displayName": stringType,
			"verifiedMinimumAge": integer(1)}),
			[]mongo.IndexModel{unique(asc("customerId"))}},
		{"carts", object([]string{"customerId", "lines"}, bson.M{"customerId": stringType, "lines": array(0, selection),
			"couponCode": stringType}),
			[]mongo.IndexModel{unique(asc("customerId"))}},
		{"orders", object([]string{"orderId", "customerId", "placedAt", "lines", "paymentMethod", "deliveryPostalCode", "shippingCharge"}, bson.M{
			"orderId": stringType, "customerId": stringType, "placedAt": dateType, "lines": array(1, orderLine),
			"paymentMethod": oneOf(shop.Prepaid, shop.CashOnDelivery), "deliveryPostalCode": stringType,
			"shippingCharge": money, "couponCode": stringType, "cancelledAt": dateType,
		}), []mongo.IndexModel{unique(asc("orderId")), {Keys: bson.D{
			{Key: "customerId", Value: 1}, {Key: "placedAt", Value: -1}, {Key: "orderId", Value: -1},
		}}}},
		{"payments", object([]string{"orderId", "capturedAmount", "capturedAt"}, bson.M{
			"orderId": stringType, "capturedAmount": money, "capturedAt": dateType,
		}), []mongo.IndexModel{unique(asc("orderId"))}},
		{"shipments", object([]string{"orderId", "shipmentId", "lines", "dispatchedAt"}, bson.M{
			"orderId": stringType, "shipmentId": stringType, "lines": array(1, selection),
			"dispatchedAt": dateType, "deliveredAt": dateType, "refusedAt": dateType, "replacementForReturnId": stringType,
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
