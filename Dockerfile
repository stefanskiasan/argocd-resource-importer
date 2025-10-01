FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git bash curl

# Install Helmify
RUN curl -L https://github.com/arttor/helmify/releases/download/v0.4.14/helmify_Linux_x86_64.tar.gz | tar -xz -C /usr/local/bin

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the plugin binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o resource-importer ./cmd/main.go

# Build Web UI
FROM node:20-alpine AS ui-builder

WORKDIR /ui

COPY web/ ./
RUN npm install && npm run build

# Final image
FROM alpine:3.19

RUN apk add --no-cache ca-certificates bash curl kubectl

# Copy binaries
COPY --from=builder /app/resource-importer /usr/local/bin/
COPY --from=builder /usr/local/bin/helmify /usr/local/bin/

# Copy Web UI
COPY --from=ui-builder /ui/dist /app/web

# Create non-root user
RUN addgroup -S argocd && adduser -S argocd -G argocd
USER argocd

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/resource-importer"]
