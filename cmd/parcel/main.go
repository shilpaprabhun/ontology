package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shilpaprabhun/ontology/fixtures"
	"github.com/shilpaprabhun/ontology/internal/graph"
	"github.com/shilpaprabhun/ontology/internal/mongostore"
	"github.com/shilpaprabhun/ontology/internal/shop"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(logger, os.Args[1:]); err != nil {
		logger.Error("parcel command failed", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: parcel serve|provision|init|seed|reseed|check-seed|bootstrap")
	}
	uri := os.Getenv("MONGO_URL")
	if uri == "" {
		return errors.New("MONGO_URL is required")
	}
	database := os.Getenv("MONGO_DATABASE")
	if database == "" {
		database = "parcel"
	}
	db, err := mongostore.Open(uri, database)
	if err != nil {
		return errors.New("invalid MongoDB connection configuration")
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = db.Close(ctx)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if args[0] == "serve" {
		return serve(ctx, db, logger)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	switch args[0] {
	case "provision", "bootstrap":
		reader, initializer, writer := os.Getenv("MONGO_API_PASSWORD"), os.Getenv("MONGO_INIT_PASSWORD"), os.Getenv("MONGO_SEED_PASSWORD")
		if reader == "" || initializer == "" || writer == "" {
			return errors.New("MONGO_API_PASSWORD, MONGO_INIT_PASSWORD and MONGO_SEED_PASSWORD are required")
		}
		if err := db.Provision(ctx, reader, initializer, writer); err != nil {
			return fmt.Errorf("database role provisioning failed: %T", err)
		}
		if args[0] == "bootstrap" {
			logger.Info("database roles provisioned")
			return bootstrap(ctx, database, logger)
		}
	case "init":
		err = db.Initialize(ctx)
	case "seed":
		err = seed(ctx, db.Seed)
	case "reseed":
		err = seed(ctx, db.Reseed)
	case "check-seed":
		data, readErr := fixtures.Seed()
		if readErr != nil {
			return readErr
		}
		err = db.CheckSeed(ctx, data)
	default:
		return errors.New("unknown parcel command")
	}
	if err == nil {
		logger.Info("database command completed", "command", args[0])
	}
	return err
}

func seed(ctx context.Context, load func(context.Context, shop.Dataset) error) error {
	data, err := fixtures.Seed()
	if err != nil {
		return err
	}
	return load(ctx, data)
}

func bootstrap(ctx context.Context, database string, logger *slog.Logger) error {
	steps := []struct {
		name, variable string
		run            func(*mongostore.Store) error
	}{
		{"initialize", "MONGO_INIT_URL", func(store *mongostore.Store) error { return store.Initialize(ctx) }},
		{"seed", "MONGO_SEED_URL", func(store *mongostore.Store) error { return seed(ctx, store.Seed) }},
	}
	for _, step := range steps {
		uri := os.Getenv(step.variable)
		if uri == "" {
			return fmt.Errorf("%s is required", step.variable)
		}
		store, err := mongostore.Open(uri, database)
		if err != nil {
			return fmt.Errorf("invalid connection configuration for %s", step.name)
		}
		err = step.run(store)
		_ = store.Close(ctx)
		if err != nil {
			return fmt.Errorf("%s database: %w", step.name, err)
		}
		logger.Info("database bootstrap step completed", "step", step.name)
	}
	return nil
}

func serve(ctx context.Context, db *mongostore.Store, logger *slog.Logger) error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	listener, err := net.Listen("tcp", net.JoinHostPort("", port))
	if err != nil {
		return err
	}
	server := &http.Server{
		Handler:           graph.NewHandler(db, db.Ping, logger),
		ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 8 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second,
	}
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	logger.Info("HTTP service listening", "port", port)
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := server.Shutdown(drain); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}
