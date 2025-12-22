package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	pb "observability_project/proto/user"
)

// UserHandlers handles HTTP requests related to users
type UserHandlers struct {
	userClient pb.UserServiceClient
}

// NewUserHandlers creates a new UserHandlers
func NewUserHandlers(userClient pb.UserServiceClient) *UserHandlers {
	return &UserHandlers{
		userClient: userClient,
	}
}

// CreateUserRequest represents the HTTP request body for creating a user
type CreateUserRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// CreateUser handles POST /api/users
func (h *UserHandlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Call User Service via gRPC
	resp, err := h.userClient.CreateUser(r.Context(), &pb.CreateUserRequest{
		Email: req.Email,
		Name:  req.Name,
	})
	if err != nil {
		log.Printf("gRPC error calling CreateUser: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Check for business logic errors
	if resp.Error != "" {
		http.Error(w, resp.Error, http.StatusBadRequest)
		return
	}

	// Return success
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(resp.User)
}

// GetUser handles GET /api/users/{id}
func (h *UserHandlers) GetUser(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from URL path
	userIDStr := r.PathValue("id") // chi v5 uses PathValue
	if userIDStr == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Call User Service via gRPC
	resp, err := h.userClient.GetUser(r.Context(), &pb.GetUserRequest{
		UserId: userID,
	})
	if err != nil {
		log.Printf("gRPC error calling GetUser: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Check for business logic errors
	if resp.Error != "" {
		http.Error(w, resp.Error, http.StatusNotFound)
		return
	}

	// Return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.User)
}

// ListUsers handles GET /api/users
func (h *UserHandlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Call User Service via gRPC
	resp, err := h.userClient.ListUsers(r.Context(), &pb.ListUsersRequest{})
	if err != nil {
		log.Printf("gRPC error calling ListUsers: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Check for business logic errors
	if resp.Error != "" {
		http.Error(w, resp.Error, http.StatusInternalServerError)
		return
	}

	// Return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"users": resp.Users,
	})
}
