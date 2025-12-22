package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"

	"observability_project/product-service/cache"
	"observability_project/product-service/server"
	pb "observability_project/proto/product"
)

func main() {
	// Get Redis connection details from the environment or use defaults
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisPassword := os.Getenv("REDIS_PASSWORD")
	// redisPassword is empty by default (no auth for local development)

	// Get gRPC port from the environment or use default
	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50052"
	}

	log.Println("Initializing OpenTelemetry...")
	cleanup := InitTracer()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := cleanup(ctx); err != nil {
			log.Printf("Error shutting down tracer: %v", err)
		}
	}()
	log.Println("OpenTelemetry initialized")

	log.Printf("Starting Product Service on port %s", grpcPort)
	log.Printf("Connecting to Redis: %s", redisAddr)

	// Create a Redis client with retry logic
	var (
		redisClient *redis.Client
		err         error
	)

	for i := 0; i < 10; i++ {
		redisClient = redis.NewClient(
			&redis.Options{
				Addr:     redisAddr,
				Password: redisPassword,
				DB:       0, // use default DB
			})

		// Adding open telemetry
		if err := redisotel.InstrumentTracing(redisClient); err != nil {
			log.Fatalf("Failed to instrument Redis: %v", err)
		}
		log.Println("Redis tracing enabled")

		// Test connection
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err = redisClient.Ping(ctx).Err()
		cancel()

		if err == nil {
			break
		}

		log.Printf("Failed to connect to Redis (attempt %d/10): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to connect to Redis after 10 attempts: %v", err)
	}
	defer redisClient.Close()

	log.Println("Redis connection established")

	// Create cache and server
	productCache := cache.NewProductCache(redisClient)
	productServer := server.NewProductServer(productCache)

	// Create a gRPC server
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	pb.RegisterProductServiceServer(grpcServer, productServer)

	// Start listening on TCP
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Handle a graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down gracefully...")
		grpcServer.GracefulStop()
	}()

	log.Printf("Product Service listening on :%s", grpcPort)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
