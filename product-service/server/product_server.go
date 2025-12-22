package server

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"

	"observability_project/product-service/cache"
	pb "observability_project/proto/product"
)

// ProductServer implements the gRPC ProductServiceServer interface
type ProductServer struct {
	pb.UnimplementedProductServiceServer // Embedded for forward compatibility
	cache                                *cache.ProductCache
}

// NewProductServer creates a new ProductServer
func NewProductServer(cache *cache.ProductCache) *ProductServer {
	return &ProductServer{
		cache: cache,
	}
}

// CreateProduct implements the CreateProduct RPC method
func (s *ProductServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	log.Printf("CreateProduct called with name=%s, price=%.2f", req.Name, req.Price)

	// Validate request
	if req.Name == "" {
		return &pb.CreateProductResponse{
			Error: "product name is required",
		}, nil
	}

	// Generate unique ID for the product
	productID := uuid.New().String()

	product := &cache.Product{
		ID:          productID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}

	// Store in cache
	err := s.cache.CreateProduct(ctx, product)
	if err != nil {
		log.Printf("Failed to create product: %v", err)
		return &pb.CreateProductResponse{
			Error: fmt.Sprintf("cache error: %v", err),
		}, nil
	}

	// Convert to protobuf Product
	pbProduct := &pb.Product{
		Id:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
	}

	return &pb.CreateProductResponse{
		Product: pbProduct,
	}, nil
}

// GetProduct implements the GetProduct RPC method
func (s *ProductServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	log.Printf("GetProduct called with productId=%s", req.ProductId)

	if req.ProductId == "" {
		return &pb.GetProductResponse{
			Error: "invalid product_id",
		}, nil
	}

	product, err := s.cache.GetProduct(ctx, req.ProductId)
	if err != nil {
		log.Printf("Failed to get product: %v", err)
		return &pb.GetProductResponse{
			Error: fmt.Sprintf("product not found: %v", err),
		}, nil
	}

	pbProduct := &pb.Product{
		Id:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
	}

	return &pb.GetProductResponse{
		Product: pbProduct,
	}, nil
}

// ListProducts implements the ListProducts RPC method
func (s *ProductServer) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	log.Printf("ListProducts called")

	products, err := s.cache.ListAllProducts(ctx)
	if err != nil {
		log.Printf("Failed to list products: %v", err)
		return &pb.ListProductsResponse{
			Error: fmt.Sprintf("cache error: %v", err),
		}, nil
	}

	// Convert to protobuf products
	var pbProducts []*pb.Product
	for _, product := range products {
		pbProducts = append(pbProducts, &pb.Product{
			Id:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Stock:       product.Stock,
		})
	}

	return &pb.ListProductsResponse{
		Products: pbProducts,
	}, nil
}

// GetUserRecentProducts implements the GetUserRecentProducts RPC method
func (s *ProductServer) GetUserRecentProducts(ctx context.Context, req *pb.GetUserRecentProductsRequest) (*pb.GetUserRecentProductsResponse, error) {
	log.Printf("GetUserRecentProducts called with userId=%d", req.UserId)

	if req.UserId <= 0 {
		return &pb.GetUserRecentProductsResponse{
			Error: "invalid user_id",
		}, nil
	}

	products, err := s.cache.GetUserRecentProducts(ctx, req.UserId)
	if err != nil {
		log.Printf("Failed to get recent products: %v", err)
		return &pb.GetUserRecentProductsResponse{
			Error: fmt.Sprintf("cache error: %v", err),
		}, nil
	}

	// Convert to protobuf products
	var pbProducts []*pb.Product
	for _, product := range products {
		pbProducts = append(pbProducts, &pb.Product{
			Id:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Stock:       product.Stock,
		})
	}

	return &pb.GetUserRecentProductsResponse{
		Products: pbProducts,
	}, nil
}
