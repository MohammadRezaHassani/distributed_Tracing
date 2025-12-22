.PHONY: proto clean build run-all help

# Generate Go code from proto files
# --go_opt=paths=source_relative
# --go-grpc_opt=paths=source_relative

proto:
	@echo "Generating Go code from proto files..."
	protoc --go_out=. --go_opt=paths=source_relative  \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/user/user.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/product/product.proto
	@echo "Proto generation complete!"

# Install required tools
install-tools:
	@echo "Installing protoc plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Done! Make sure protoc is installed on your system."

# Clean generated files
clean:
	find proto -name "*.pb.go" -delete
	@echo "Cleaned generated files"

# Build all services
build:
	@echo "Building all services..."
	cd api-gateway && go build -o ../bin/api-gateway .
	cd user-service && go build -o ../bin/user-service .
	cd product-service && go build -o ../bin/product-service .
	@echo "Build complete!"

# Help command
help:
	@echo "Available commands:"
	@echo "  make install-tools  - Install protoc Go plugins"
	@echo "  make proto         - Generate Go code from proto files"
	@echo "  make build         - Build all services"
	@echo "  make clean         - Remove generated proto files"