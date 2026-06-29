# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy dependency files and download modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o /readapp .

# Production stage
FROM alpine:latest

# Install ca-certificates for secure connections (e.g. secure SSH/SFTP)
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the compiled binary from the builder stage
COPY --from=builder /readapp .

# Expose the application port
EXPOSE 9009

# Command to run the application
CMD ["./readapp"]
