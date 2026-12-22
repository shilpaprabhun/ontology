package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shilpaprabhun/ontology/internal/shop"
)

type testStore struct {
	Store
	priceCalls int
	catCalls   int
}

func (s *testStore) Brand(_ context.Context, _ string) (*shop.Brand, error) {
	return nil, errors.New("private store error")
}

func (s *testStore) Categories(_ context.Context, _ int, _ string) ([]shop.Category, error) {
	s.catCalls++
	return []shop.Category{{ID: "cat-a", Name: "Category A"}}, nil
}

func (s *testStore) Category(_ context.Context, id string) (*shop.Category, error) {
	return &shop.Category{ID: id}, nil
}

func (s *testStore) CategoryProducts(_ context.Context, _ string, _ int, _ string) ([]shop.Product, error) {
	return []shop.Product{{ID: "sku-a"}, {ID: "sku-b"}}, nil
}

func (s *testStore) Prices(_ context.Context, _ []string) (map[string]shop.Money, error) {
	s.priceCalls++
	return map[string]shop.Money{"sku-a": {Amount: "1.00", Currency: "INR"}, "sku-b": {Amount: "2.00", Currency: "INR"}}, nil
}

func request(handler http.Handler, query string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"query": query})
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	return response
}

func TestSanitizedFieldErrorAndInvalidPagination(t *testing.T) {
	store := new(testStore)
	handler := NewHandler(store, nil, nil)
	response := request(handler, `{ categories(limit: 1) { items { categoryId } } brand(brandId: "missing") { name } }`)
	body := response.Body.String()
	if response.Code != 200 || !strings.Contains(body, `"categoryId":"cat-a"`) ||
		!strings.Contains(body, `"path":["brand"]`) || !strings.Contains(body, "INTERNAL_SERVER_ERROR") ||
		strings.Contains(body, "private store error") {
		t.Fatalf("unexpected GraphQL result: %d %s", response.Code, body)
	}
	response = request(handler, `{ categories(limit: 101) { items { categoryId } } }`)
	if !strings.Contains(response.Body.String(), "BAD_USER_INPUT") || store.catCalls != 1 {
		t.Fatalf("invalid limit reached the store: %d %s", store.catCalls, response.Body.String())
	}
	response = request(handler, `{ categories(cursor: "eyJpIjoieCIsInAiOiJhIn0") { items { categoryId } } }`)
	if !strings.Contains(response.Body.String(), "BAD_USER_INPUT") || store.catCalls != 1 {
		t.Fatalf("invalid cursor reached the store: %s", response.Body.String())
	}
}

func TestBatchSelectedPrices(t *testing.T) {
	store := new(testStore)
	handler := NewHandler(store, nil, nil)
	response := request(handler, `{ categoryProducts(categoryId: "cat-a") { items { productId } } }`)
	if strings.Contains(response.Body.String(), "errors") || store.priceCalls != 0 {
		t.Fatalf("unselected prices looked up: %s", response.Body.String())
	}
	response = request(handler, `{ categoryProducts(categoryId: "cat-a") { items { productId ...Price } } }
		fragment Price on Product { listPrice { amount } }`)
	if strings.Contains(response.Body.String(), "errors") || store.priceCalls != 1 ||
		!strings.Contains(response.Body.String(), `"amount":"2.00"`) {
		t.Fatalf("selected prices were not batched: %s", response.Body.String())
	}
}

func TestRejectInvalidAndOverBudgetRequests(t *testing.T) {
	store := new(testStore)
	handler := NewHandler(store, nil, nil)
	// Each alias is evaluated and contributes its page size to the cost.
	var overBudget strings.Builder
	overBudget.WriteByte('{')
	for i := range 10 {
		fmt.Fprintf(&overBudget, "page%d: categories(limit: 100) { items { categoryId name } } ", i)
	}
	overBudget.WriteByte('}')
	for _, query := range []string{"{ missingField }", overBudget.String()} {
		response := request(handler, query)
		if response.Code < 400 || store.catCalls != 0 || strings.Contains(response.Body.String(), `"data"`) {
			t.Fatalf("invalid operation executed: %d %s", response.Code, response.Body.String())
		}
	}

	response := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(`{"secret":"never echo"`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(response, req)
	if response.Code != 400 || strings.Contains(response.Body.String(), "never echo") {
		t.Fatalf("malformed body: %d %s", response.Code, response.Body.String())
	}
}
