# Build stage
FROM golang:1.25.5-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Final stage
FROM alpine:latest

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/main .

# Copy the views directory (for email templates)
COPY --from=builder /app/views ./views

# Copy the .env file (optional, usually handled by docker-compose or env vars)
# COPY --from=builder /app/.env .

# Expose the port the app runs on
EXPOSE 8083

# Command to run the executable
CMD ["./main"]
