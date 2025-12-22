package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Product represents a product in the cache
type Product struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Stock       int32
}

// ProductCache handles Redis operations for products
type ProductCache struct {
	client *redis.Client
}

// NewProductCache creates a new product cache
func NewProductCache(client *redis.Client) *ProductCache {
	return &ProductCache{client: client}
}

// CreateProduct stores a product in Redis
func (c *ProductCache) CreateProduct(ctx context.Context, product *Product) error {
	// Serialize product to JSON
	data, err := json.Marshal(product)
	if err != nil {
		return fmt.Errorf("failed to marshal product: %w", err)
	}

	// Store in Redis with the key pattern "product:{id}"
	key := fmt.Sprintf("product:%s", product.ID)

	err = c.client.Set(ctx, key, data, 0).Err() // 0 means no expiration
	if err != nil {
		return fmt.Errorf("failed to store product: %w", err)
	}

	// Also add to a set of all product IDs for listing
	err = c.client.SAdd(ctx, "product:all", product.ID).Err()
	if err != nil {
		return fmt.Errorf("failed to add to product set: %w", err)
	}

	return nil
}

// GetProduct retrieves a product by ID from Redis
func (c *ProductCache) GetProduct(ctx context.Context, productID string) (*Product, error) {
	key := fmt.Sprintf("product:%s", productID)

	data, err := c.client.Get(ctx, key).Result()

	if errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("product not found: %s", productID)
	} else if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	var product Product

	err = json.Unmarshal([]byte(data), &product)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal product: %w", err)
	}

	return &product, nil
}

// ListAllProducts retrieves all products from Redis
func (c *ProductCache) ListAllProducts(ctx context.Context) ([]*Product, error) {
	// Get all product IDs from the set
	productIDs, err := c.client.SMembers(ctx, "product:all").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to list product IDs: %w", err)
	}

	var products []*Product

	for _, id := range productIDs {
		product, err := c.GetProduct(ctx, id)
		if err != nil {
			// Log error but continue with other products
			continue
		}

		products = append(products, product)
	}

	return products, nil
}

// SetUserRecentProducts stores a list of recently viewed products for a user
func (c *ProductCache) SetUserRecentProducts(ctx context.Context, userID int64, productIDs []string) error {
	key := fmt.Sprintf("user:%d:recent_products", userID)

	// Store as a list (LPUSH for the most recent first)
	// Clear the existing list first
	c.client.Del(ctx, key)

	if len(productIDs) > 0 {
		// Convert []string to []interface{} for Redis
		values := make([]interface{}, len(productIDs))
		for i, id := range productIDs {
			values[i] = id
		}

		err := c.client.RPush(ctx, key, values...).Err()
		if err != nil {
			return fmt.Errorf("failed to set recent products: %w", err)
		}

		// Set expiration (e.g., 24 hours)
		c.client.Expire(ctx, key, 24*time.Hour)
	}

	return nil
}

// GetUserRecentProducts retrieves recently viewed products for a user
func (c *ProductCache) GetUserRecentProducts(ctx context.Context, userID int64) ([]*Product, error) {
	key := fmt.Sprintf("user:%d:recent_products", userID)

	// Get product IDs from a list

	productIDs, err := c.client.LRange(ctx, key, 0, -1).Result()
	if errors.Is(err, redis.Nil) {
		return []*Product{}, nil // No recent products
	} else if err != nil {
		return nil, fmt.Errorf("failed to get recent products: %w", err)
	}

	// Fetch each product
	var products []*Product

	for _, id := range productIDs {
		product, err := c.GetProduct(ctx, id)
		if err != nil {
			// Product might have been deleted, skip it
			continue
		}
		products = append(products, product)
	}

	return products, nil
}
