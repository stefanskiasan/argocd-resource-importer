.PHONY: build test run docker-build docker-run clean install-deps

# Variables
BINARY_NAME=resource-importer
DOCKER_IMAGE=ghcr.io/stefanskiasan/argocd-resource-importer
VERSION?=latest

# Build the binary
build:
	go build -o $(BINARY_NAME) ./cmd/main.go

# Run tests
test:
	go test -v ./...

# Run the server locally
run:
	go run ./cmd/main.go server

# Install Go dependencies
install-deps:
	go mod download
	go mod tidy

# Install Helmify
install-helmify:
	curl -L https://github.com/arttor/helmify/releases/download/v0.4.14/helmify_Linux_x86_64.tar.gz | tar -xz -C /usr/local/bin

# Build Web UI
build-ui:
	cd web && npm install && npm run build

# Build Docker image
docker-build:
	docker build -t $(DOCKER_IMAGE):$(VERSION) .

# Run Docker container
docker-run:
	docker run -p 8080:8080 \
		-v ~/.kube/config:/home/argocd/.kube/config \
		$(DOCKER_IMAGE):$(VERSION) server

# Push Docker image
docker-push:
	docker push $(DOCKER_IMAGE):$(VERSION)

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -rf output/
	rm -rf web/dist/

# Development setup
dev-setup: install-deps install-helmify
	cd web && npm install

# Run discovery
discover:
	./$(BINARY_NAME) discover

# Help
help:
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  test         - Run tests"
	@echo "  run          - Run the server locally"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run Docker container"
	@echo "  clean        - Clean build artifacts"
	@echo "  dev-setup    - Setup development environment"
	@echo "  discover     - Run discovery"
