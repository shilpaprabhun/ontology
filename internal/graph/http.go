package graph

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

const contentType = "application/graphql-response+json"
const maxBodyBytes = 64 << 10
const complexityLimit = 2000

func NewHandler(store Store, ready func(context.Context) error, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	resolver := &Resolver{store: store, logger: logger}
	config := Config{Resolvers: resolver}
	config.Complexity.Query.Categories = func(child int, limit *int, _ *string) int {
		return pageCost(child, limit)
	}
	config.Complexity.Query.CategoryProducts = func(child int, _ string, limit *int, _ *string) int {
		return pageCost(child, limit)
	}
	config.Complexity.Query.CustomerOrders = config.Complexity.Query.CategoryProducts
	config.Complexity.Query.OrderShipments = config.Complexity.Query.CategoryProducts
	config.Complexity.Cart.Lines = func(child int) int { return 1 + 3*child }
	config.Complexity.Order.Lines = config.Complexity.Cart.Lines
	config.Complexity.Shipment.Lines = config.Complexity.Cart.Lines

	server := handler.New(NewExecutableSchema(config))
	server.AddTransport(jsonTransport{})
	server.Use(extension.FixedComplexityLimit(complexityLimit))
	server.SetRecoverFunc(func(ctx context.Context, _ any) error {
		logger.ErrorContext(ctx, "GraphQL resolver panicked")
		return graphqlError("The requested data could not be read.", "INTERNAL_SERVER_ERROR")
	})

	var sequence atomic.Uint64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ready(ctx); err != nil {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ready\n")
	})
	mux.HandleFunc("POST /graphql", func(w http.ResponseWriter, r *http.Request) {
		start := graphql.Now()
		requestID := strconv.FormatUint(sequence.Add(1), 10)
		w.Header().Set("X-Request-ID", requestID)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", contentType)
		response := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		var operation string
		defer func() {
			logger.Info("GraphQL request", "operation", operation, "status", response.status,
				"duration", time.Since(start), "request_id", requestID)
		}()
		requestType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if requestType != "application/json" {
			writeRequestError(response, http.StatusUnsupportedMediaType, "Send an application/json request.")
			return
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeRequestError(response, http.StatusRequestEntityTooLarge, "Request exceeds the size limit.")
			} else {
				writeRequestError(response, http.StatusBadRequest, "Unable to read the request.")
			}
			return
		}
		var input *graphql.RawParams
		if err := json.Unmarshal(raw, &input); err != nil || input == nil {
			writeRequestError(response, http.StatusBadRequest, "Invalid GraphQL JSON request.")
			return
		}
		if validOperationName(input.OperationName) {
			operation = input.OperationName
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		input.Headers = r.Header
		input.ReadTime = graphql.TraceTiming{Start: start, End: graphql.Now()}
		ctx = context.WithValue(ctx, rawGraphQLParams{}, input)
		server.ServeHTTP(response, r.WithContext(ctx))
	})
	return mux
}

func pageCost(child int, limit *int) int {
	size := DefaultPageSize
	if limit != nil {
		size = min(MaxPageSize, max(1, *limit))
	}
	return 5 + size*child
}

func validOperationName(s string) bool {
	if len(s) > 100 {
		return false
	}
	for i, char := range s {
		letter := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
		if !letter && char != '_' && !(i > 0 && char >= '0' && char <= '9') {
			return false
		}
	}
	return true
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

type requestErrorResponse struct {
	Errors gqlerror.List `json:"errors"`
}

type rawGraphQLParams struct{}
type jsonTransport struct{}

func (jsonTransport) Supports(r *http.Request) bool {
	return r.Method == http.MethodPost
}

func (jsonTransport) Do(w http.ResponseWriter, r *http.Request, executor graphql.GraphExecutor) {
	ctx := r.Context()
	params := ctx.Value(rawGraphQLParams{}).(*graphql.RawParams)
	operation, errors := executor.CreateOperationContext(ctx, params)
	if len(errors) > 0 {
		response := executor.DispatchError(graphql.WithOperationContext(ctx, operation), errors)
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(requestErrorResponse{Errors: response.Errors})
		return
	}
	responses, ctx := executor.DispatchOperation(ctx, operation)
	_ = json.NewEncoder(w).Encode(responses(ctx))
}

func writeRequestError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(requestErrorResponse{Errors: gqlerror.List{graphqlError(message, "BAD_REQUEST")}})
}
