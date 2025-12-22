package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	pb "observability_project/proto/product"
)

// ProductHandlers handles HTTP requests related to products
type ProductHandlers struct {
	productClient pb.ProductServiceClient
}

// NewProductHandlers creates a new ProductHandlers
func NewProductHandlers(productClient pb.ProductServiceClient) *ProductHandlers {
	return &ProductHandlers{
		productClient: productClient,
	}
}

// CreateProductRequest represents the HTTP request body for creating a product
type CreateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int32   `json:"stock"`
}

// CreateProduct handles POST /api/products
func (h *ProductHandlers) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Call Product Service via gRPC
	resp, err := h.productClient.CreateProduct(r.Context(), &pb.CreateProductRequest{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	})
	if err != nil {
		log.Printf("gRPC error calling CreateProduct: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if resp.Error != "" {
		http.Error(w, resp.Error, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp.Product)
}

// GetProduct handles GET /api/products/{id}
func (h *ProductHandlers) GetProduct(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("id")
	if productID == "" {
		http.Error(w, "Missing product ID", http.StatusBadRequest)
		return
	}

	// Call Product Service via gRPC
	resp, err := h.productClient.GetProduct(r.Context(), &pb.GetProductRequest{
		ProductId: productID,
	})
	if err != nil {
		log.Printf("gRPC error calling GetProduct: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if resp.Error != "" {
		http.Error(w, resp.Error, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Product)
}

// ListProducts handles GET /api/products
func (h *ProductHandlers) ListProducts(w http.ResponseWriter, r *http.Request) {
	// Call Product Service via gRPC
	resp, err := h.productClient.ListProducts(r.Context(), &pb.ListProductsRequest{})
	if err != nil {
		log.Printf("gRPC error calling ListProducts: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if resp.Error != "" {
		http.Error(w, resp.Error, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"products": resp.Products,
	})
}

// GetUserRecentProducts handles GET /api/users/{id}/recent-products
func (h *ProductHandlers) GetUserRecentProducts(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.PathValue("id")
	if userIDStr == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Call Product Service via gRPC
	resp, err := h.productClient.GetUserRecentProducts(r.Context(), &pb.GetUserRecentProductsRequest{
		UserId: userID,
	})
	if err != nil {
		log.Printf("gRPC error calling GetUserRecentProducts: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if resp.Error != "" {
		http.Error(w, resp.Error, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"products": resp.Products,
	})
}
