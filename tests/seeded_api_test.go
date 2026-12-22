//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSeededAPI(t *testing.T) {
	base := strings.TrimRight(os.Getenv("PARCEL_TEST_URL"), "/")
	if base == "" {
		t.Fatal("PARCEL_TEST_URL must point to the running seeded API")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	status, err := client.Get(base + "/ready")
	if err != nil {
		t.Fatal(err)
	}
	_ = status.Body.Close()
	if status.StatusCode != http.StatusOK {
		t.Fatalf("readiness returned %d", status.StatusCode)
	}
	query := func(t *testing.T, operation string, variables map[string]any) map[string]any {
		t.Helper()
		body, err := json.Marshal(map[string]any{"query": operation, "variables": variables})
		if err != nil {
			t.Fatal(err)
		}
		request, err := http.NewRequest(http.MethodPost, base+"/graphql", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/graphql-response+json")
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		raw, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		if err != nil {
			t.Fatal(err)
		}
		var result struct {
			Data   map[string]any    `json:"data"`
			Errors []json.RawMessage `json:"errors"`
		}
		if err := json.Unmarshal(raw, &result); err != nil || response.StatusCode != http.StatusOK ||
			response.Header.Get("Content-Type") != "application/graphql-response+json" || len(result.Errors) > 0 || result.Data == nil {
			t.Fatalf("unexpected GraphQL result: HTTP %d, parse error %v, body %s", response.StatusCode, err, raw)
		}
		return result.Data
	}

	t.Run("shopper journey across all contexts", func(t *testing.T) {
		got := query(t, `query SeededShopper($customer:ID!, $order:ID!, $product:ID!) {
			brand(brandId:"brand-demo"){ brandId name }
			categories(limit:2){ items{categoryId} }
			product(productId:$product){productId brandName listPrice{amount currency}}
			categoryProducts(categoryId:"cat-000",limit:100){items{productId listPrice{amount currency}}}
			stock(productId:"sku-sold-out"){availableQuantity}
			customer(customerId:$customer){displayName}
			cart(customerId:$customer){lines{productId quantity} estimatedTotal{amount currency}}
			order(orderId:$order){orderId total{amount currency} lines{productId quantity unitPrice{amount currency}}}
			customerOrders(customerId:$customer){items{orderId}}
			payment(orderId:$order){capturedAmount{amount currency}}
			orderShipments(orderId:$order){items{shipmentId deliveredAt lines{productId quantity}}}
		}`, map[string]any{"customer": "customer-demo", "order": "order-demo", "product": "sku-demo"})
		category := got["categoryProducts"].(map[string]any)
		var demo any
		for _, item := range category["items"].([]any) {
			product := item.(map[string]any)
			if product["productId"] == "sku-demo" {
				demo = product
			}
		}
		assertJSON(t, demo, `{"productId":"sku-demo","listPrice":{"amount":"500.00","currency":"INR"}}`)
		delete(got, "categoryProducts")
		assertJSON(t, got, `{
			"brand":{"brandId":"brand-demo","name":"Demo Brand"},
			"categories":{"items":[{"categoryId":"cat-000"},{"categoryId":"cat-001"}]},
			"product":{"productId":"sku-demo","brandName":"Demo Brand","listPrice":{"amount":"500.00","currency":"INR"}},
			"stock":{"availableQuantity":0},
			"customer":{"displayName":"Demo Shopper"},
			"cart":{"lines":[{"productId":"sku-demo","quantity":2}],"estimatedTotal":{"amount":"1000.00","currency":"INR"}},
			"order":{"orderId":"order-demo","total":{"amount":"900.00","currency":"INR"},"lines":[{"productId":"sku-demo","quantity":2,"unitPrice":{"amount":"450.00","currency":"INR"}}]},
			"customerOrders":{"items":[{"orderId":"order-demo"}]},
			"payment":{"capturedAmount":{"amount":"900.00","currency":"INR"}},
			"orderShipments":{"items":[{"shipmentId":"shipment-a","deliveredAt":"2026-12-07T09:30:00Z","lines":[{"productId":"sku-demo","quantity":1}]},{"shipmentId":"shipment-b","deliveredAt":null,"lines":[{"productId":"sku-demo","quantity":1}]}]}
		}`)
	})
	t.Run("empty and absent reads", func(t *testing.T) {
		got := query(t, `{
			emptyProducts:categoryProducts(categoryId:"cat-empty"){items{productId} nextCursor}
			missingCategory:categoryProducts(categoryId:"unknown"){items{productId}}
			emptyOrders:customerOrders(customerId:"customer-no-orders"){items{orderId}}
			missingCustomer:customerOrders(customerId:"unknown"){items{orderId}}
			emptyCart:cart(customerId:"customer-0550"){lines{quantity} estimatedTotal{amount currency}}
			missingCart:cart(customerId:"customer-no-orders"){customerId}
			missingPayment:payment(orderId:"order-2400"){orderId}
			emptyShipments:orderShipments(orderId:"order-1800"){items{shipmentId}}
			missingShipmentParent:orderShipments(orderId:"unknown"){items{shipmentId}}
		}`, nil)
		assertJSON(t, got, `{"emptyProducts":{"items":[],"nextCursor":null},"missingCategory":null,
			"emptyOrders":{"items":[]},"missingCustomer":null,
			"emptyCart":{"lines":[],"estimatedTotal":{"amount":"0.00","currency":"INR"}},"missingCart":null,
			"missingPayment":null,"emptyShipments":{"items":[]},"missingShipmentParent":null}`)
	})

	t.Run("stable cursor pages", func(t *testing.T) {
		cases := []struct {
			field, operation, first, second string
		}{
			{"categories", `query Page($cursor:String) { categories(limit:2,cursor:$cursor) { items{categoryId} nextCursor } }`,
				`[{"categoryId":"cat-000"},{"categoryId":"cat-001"}]`, `[{"categoryId":"cat-002"},{"categoryId":"cat-003"}]`},
			{"categoryProducts", `query Page($cursor:String) { categoryProducts(categoryId:"cat-000",limit:2,cursor:$cursor) { items{productId} nextCursor } }`,
				`[{"productId":"sku-0019"},{"productId":"sku-0038"}]`, `[{"productId":"sku-0057"},{"productId":"sku-0076"}]`},
			{"customerOrders", `query Page($cursor:String) { customerOrders(customerId:"customer-tied-orders",limit:2,cursor:$cursor) { items{orderId} nextCursor } }`,
				`[{"orderId":"ord-b"},{"orderId":"ord-a"}]`, `[{"orderId":"ord-c"}]`},
			{"orderShipments", `query Page($cursor:String) { orderShipments(orderId:"order-demo",limit:1,cursor:$cursor) { items{shipmentId} nextCursor } }`,
				`[{"shipmentId":"shipment-a"}]`, `[{"shipmentId":"shipment-b"}]`},
		}
		for _, tc := range cases {
			t.Run(tc.field, func(t *testing.T) {
				first := query(t, tc.operation, nil)[tc.field].(map[string]any)
				assertJSON(t, first["items"], tc.first)
				next, ok := first["nextCursor"].(string)
				if !ok || next == "" {
					t.Fatalf("%s returned no next cursor", tc.field)
				}
				second := query(t, tc.operation, map[string]any{"cursor": next})[tc.field].(map[string]any)
				assertJSON(t, second["items"], tc.second)
			})
		}
	})
}

func assertJSON(t *testing.T, actual any, expected string) {
	t.Helper()
	var want any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, want) {
		gotBytes, _ := json.Marshal(actual)
		wantBytes, _ := json.Marshal(want)
		t.Fatalf("returned %s, expected %s", gotBytes, wantBytes)
	}
}
