package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"observability_project/api-gateway/handlers"
	middlewares "observability_project/api-gateway/middleware"
	productPb "observability_project/proto/product"
	userPb "observability_project/proto/user"
)

func main() {
	// Get configuration from the environment
	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	userServiceAddr := os.Getenv("USER_SERVICE_ADDR")
	if userServiceAddr == "" {
		userServiceAddr = "localhost:50051"
	}

	productServiceAddr := os.Getenv("PRODUCT_SERVICE_ADDR")
	if productServiceAddr == "" {
		productServiceAddr = "localhost:50052"
	}

	log.Printf("Starting API Gateway on port %s", httpPort)

	log.Printf("User Service address: %s", userServiceAddr)

	log.Printf("Product Service address: %s", productServiceAddr)

	cleanup := InitTracer() // ← Calls our function

	// Register cleanup to run on exit
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := cleanup(ctx); err != nil { // ← Calls the returned function
			log.Printf("Error shutting down tracer: %v", err)
		}
	}()

	// Connect to User Service via gRPC
	log.Println("Connecting to User Service...")

	userConn, err := grpc.NewClient(
		userServiceAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		log.Fatalf("Failed to connect to User Service: %v", err)
	}
	defer userConn.Close()

	userClient := userPb.NewUserServiceClient(userConn)
	log.Println("Connected to User Service")

	// Connect to Product Service via gRPC
	log.Println("Connecting to Product Service...")
	productConn, err := grpc.NewClient(
		productServiceAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		log.Fatalf("Failed to connect to Product Service: %v", err)
	}

	defer productConn.Close()

	productClient := productPb.NewProductServiceClient(productConn)
	log.Println("Connected to Product Service")

	// Create handlers
	userHandlers := handlers.NewUserHandlers(userClient)
	productHandlers := handlers.NewProductHandlers(productClient)

	// Set up an HTTP router
	r := chi.NewRouter()

	// Middleware
	r.Use(middlewares.Tracing)                  // OpenTelemetry tracing
	r.Use(middleware.Logger)                    // Logs HTTP requests
	r.Use(middleware.Recoverer)                 // Recovers from panics
	r.Use(middleware.RequestID)                 // Adds request ID to context
	r.Use(middleware.RealIP)                    // Gets real IP from proxies
	r.Use(middleware.Timeout(60 * time.Second)) // Request timeout

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// User routes
	r.Route("/api/users", func(r chi.Router) {
		r.Post("/", userHandlers.CreateUser)                                  // POST /api/users
		r.Get("/", userHandlers.ListUsers)                                    // GET /api/users
		r.Get("/{id}", userHandlers.GetUser)                                  // GET /api/users/{id}
		r.Get("/{id}/recent-products", productHandlers.GetUserRecentProducts) // GET /api/users/{id}/recent-products
	})

	// Product routes
	r.Route("/api/products", func(r chi.Router) {
		r.Post("/", productHandlers.CreateProduct) // POST /api/products
		r.Get("/", productHandlers.ListProducts)   // GET /api/products
		r.Get("/{id}", productHandlers.GetProduct) // GET /api/products/{id}
	})

	// Create an HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", httpPort),
		Handler: r,
	}

	// Start server in goroutine
	go func() {
		log.Printf("API Gateway listening on :%s", httpPort)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for the interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down API Gateway...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("API Gateway stopped")
}
