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

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"

	pb "observability_project/proto/user"
	"observability_project/user-service/repository"
	"observability_project/user-service/server"
)

func main() {
	// Get database connection string from the environment or use default
	dbURL := os.Getenv("DATABASE_URL")

	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/users_db?sslmode=disable"
	}

	// Get gRPC port from the environment or use default
	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50051"
	}

	log.Printf("Connecting to database: %s", dbURL)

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

	// Create a database connection pool with retry logic
	var (
		dbPool *pgxpool.Pool
		err    error
	)

	for i := 0; i < 10; i++ {
		dbPool, err = pgxpool.New(context.Background(), dbURL)
		if err == nil {
			break
		}
		log.Printf("Failed to connect to database (attempt %d/10): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to connect to database after 10 attempts: %v", err)
	}
	defer dbPool.Close()

	log.Println("Database connection established")

	// Initialize database schema
	repo := repository.NewUserRepository(dbPool)
	if err := repo.InitSchema(context.Background()); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	log.Println("Database schema initialized")

	log.Printf("Starting User Service on port %s", grpcPort)

	// Create a gRPC server
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	userServer := server.NewUserServer(repo)

	pb.RegisterUserServiceServer(grpcServer, userServer)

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

	log.Printf("User Service listening on :%s", grpcPort)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
