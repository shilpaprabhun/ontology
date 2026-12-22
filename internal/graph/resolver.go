package graph

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/shilpaprabhun/ontology/internal/graph/model"
	"github.com/shilpaprabhun/ontology/internal/shop"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

type Store interface {
	Categories(context.Context, int, string) ([]shop.Category, error)
	Category(context.Context, string) (*shop.Category, error)
	Brand(context.Context, string) (*shop.Brand, error)
	CategoryProducts(context.Context, string, int, string) ([]shop.Product, error)
	Product(context.Context, string) (*shop.Product, error)
	Prices(context.Context, []string) (map[string]shop.Money, error)
	Stock(context.Context, string) (*shop.Stock, error)
	Customer(context.Context, string) (*shop.Customer, error)
	CustomerOrders(context.Context, string, int, time.Time, string) ([]shop.Order, error)
	Cart(context.Context, string) (*shop.Cart, error)
	Order(context.Context, string) (*shop.Order, error)
	Payment(context.Context, string) (*shop.Payment, error)
	OrderShipments(context.Context, string, int, string) ([]shop.Shipment, error)
}

type Resolver struct {
	store  Store
	logger *slog.Logger
}

func (r *Resolver) storeError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	r.logger.ErrorContext(ctx, "GraphQL read failed", "field", graphql.GetFieldContext(ctx).Field.Name,
		"error_type", fmt.Sprintf("%T", err))
	return graphqlError("The requested data could not be read.", "INTERNAL_SERVER_ERROR")
}

func graphqlError(message, code string) *gqlerror.Error {
	return &gqlerror.Error{Message: message, Extensions: map[string]any{"code": code}}
}

func money(value shop.Money) *model.Money {
	return &model.Money{Amount: value.Amount, Currency: value.Currency}
}

func product(row shop.Product) *model.Product {
	return &model.Product{ProductID: row.ID, CategoryID: row.CategoryID, Name: row.Name,
		Description: row.Description, BrandID: row.BrandID, BrandName: row.BrandName}
}

func order(row shop.Order) (*model.Order, error) {
	total, err := row.Total()
	if err != nil {
		return nil, err
	}
	lines := make([]*model.OrderLine, 0, len(row.Lines))
	for _, line := range row.Lines {
		lines = append(lines, &model.OrderLine{ProductID: line.ProductID, Quantity: line.Quantity, UnitPrice: money(line.UnitPrice)})
	}
	return &model.Order{OrderID: row.ID, CustomerID: row.CustomerID, PlacedAt: row.PlacedAt.UTC(), Lines: lines, Total: money(total)}, nil
}

func shipment(row shop.Shipment) *model.Shipment {
	lines := make([]*model.ShipmentLine, 0, len(row.Lines))
	for _, line := range row.Lines {
		lines = append(lines, &model.ShipmentLine{ProductID: line.ProductID, Quantity: line.Quantity})
	}
	var delivered *time.Time
	if row.DeliveredAt != nil {
		utc := row.DeliveredAt.UTC()
		delivered = &utc
	}
	return &model.Shipment{OrderID: row.OrderID, ShipmentID: row.ID, Lines: lines,
		DispatchedAt: row.DispatchedAt.UTC(), DeliveredAt: delivered}
}

func selectionIncludes(ctx context.Context, parent, field, childType, childField string) bool {
	for _, selected := range graphql.CollectFieldsCtx(ctx, []string{parent}) {
		if selected.Name != field {
			continue
		}
		if childField == "" {
			return true
		}
		for _, child := range graphql.CollectFields(graphql.GetOperationContext(ctx), selected.Selections, []string{childType}) {
			if child.Name == childField {
				return true
			}
		}
	}
	return false
}
