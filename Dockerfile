# Multi-stage build untuk aplikasi Go
FROM golang:1.24-alpine AS builder

# Install dependencies yang dibutuhkan
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build aplikasi
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

# Build gmail token generator
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gmail-token-generator ./cmd/gmail-token-generator

# Final stage - minimal image
FROM alpine:latest

# Install ca-certificates dan wget untuk HTTPS requests dan health check
RUN apk --no-cache add ca-certificates tzdata wget

# Set timezone
ENV TZ=Asia/Jakarta

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary dari builder stage
COPY --from=builder /app/main .

# Copy static files dari builder stage
COPY --from=builder /app/static ./static

# Copy migration files
COPY --from=builder /app/migrations ./migrations

# Copy email credentials and token files
COPY --from=builder /app/credentials.json ./credentials.json

# Create gmail directory
RUN mkdir -p ./gmail

# Copy gmail token generator
COPY --from=builder /app/gmail-token-generator ./gmail-token-generator

# Copy token setup script
COPY --from=builder /app/scripts ./scripts
RUN chmod +x ./scripts/setup-gmail-token.sh

# Change ownership ke appuser
RUN chown -R appuser:appgroup /app

# Switch ke non-root user
USER appuser
# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/v2/health || exit 1

# Run aplikasi
CMD ["./main"]
