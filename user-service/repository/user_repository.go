package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

var tracer = otel.Tracer("user-service/repository")

// User represents a user in the database
type User struct {
	ID        int64
	Email     string
	Name      string
	CreatedAt time.Time
}

// UserRepository handles database operations for users
type UserRepository struct {
	db *pgxpool.Pool
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser inserts a new user into the database
func (r *UserRepository) CreateUser(ctx context.Context, email, name string) (*User, error) {
	ctx, span := tracer.Start(ctx, "CreateUser")
	defer span.End()

	user := &User{
		Email:     email,
		Name:      name,
		CreatedAt: time.Now(),
	}

	// SQL query to insert user and return the generated ID
	query := `
		INSERT INTO users (email, name, created_at)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	span.SetAttributes(
		attribute.String("db.system", "postgresql"),
		attribute.String("db.operation", "INSERT"),
		attribute.String("db.table", "users"),
		attribute.String("db.statement", query),
	)

	err := r.db.QueryRow(ctx, query, user.Email, user.Name, user.CreatedAt).Scan(&user.ID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to create user")

		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	span.SetAttributes(attribute.Int64("user.id", user.ID))
	span.SetStatus(codes.Ok, "user created successfully")

	return user, nil
}

// GetUserByID retrieves a user by their ID
func (r *UserRepository) GetUserByID(ctx context.Context, userID int64) (*User, error) {
	ctx, span := tracer.Start(ctx, "GetUserByID")
	defer span.End()

	user := &User{}

	query := `
		SELECT id, email, name, created_at
		FROM users
		WHERE id = $1
	`

	span.SetAttributes(
		attribute.String("db.system", "postgresql"),
		attribute.String("db.operation", "SELECT"),
		attribute.String("db.table", "users"),
		attribute.String("db.statement", query),
		attribute.Int64("user.id", userID), // The user ID we're querying for
	)

	err := r.db.QueryRow(ctx, query, userID).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.CreatedAt,
	)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get user")

		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	span.SetStatus(codes.Ok, "user retrieved successfully")

	return user, nil
}

// ListAllUsers retrieves all users from the database
func (r *UserRepository) ListAllUsers(ctx context.Context) ([]*User, error) {
	ctx, span := tracer.Start(ctx, "ListAllUsers")
	defer span.End()

	query := `
		SELECT id, email, name, created_at
		FROM users
		ORDER BY created_at DESC
	`

	span.SetAttributes(
		attribute.String("db.system", "postgresql"),
		attribute.String("db.operation", "SELECT"),
		attribute.String("db.table", "users"),
		attribute.String("db.statement", query),
	)

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to scan user")

		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		err := rows.Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "failed to scan user")

			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	span.SetAttributes(attribute.Int("user.count", len(users)))
	span.SetStatus(codes.Ok, "users listed successfully")

	return users, nil
}

// InitSchema creates the user's table if it doesn't exist
func (r *UserRepository) InitSchema(ctx context.Context) error {
	ctx, span := tracer.Start(ctx, "InitSchema")
	defer span.End()

	query := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			email VARCHAR(255) UNIQUE NOT NULL,
			name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)
	`

	span.SetAttributes(
		attribute.String("db.system", "postgresql"),
		attribute.String("db.operation", "CREATE TABLE"),
		attribute.String("db.table", "users"),
		attribute.String("db.statement", query),
	)

	_, err := r.db.Exec(ctx, query)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to create schema")

		return fmt.Errorf("failed to create schema: %w", err)
	}

	span.SetStatus(codes.Ok, "schema initialized successfully")

	return nil
}
