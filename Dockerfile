FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o fisherd

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/fisherd .
COPY --from=builder /app/web ./web
COPY --from=builder /app/config ./config
COPY --from=builder /app/scripts ./scripts

EXPOSE 8080
CMD ["./fisherd"]
# Multi-stage build for optimal size
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o fisherd

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/fisherd .

# Copy website files
COPY *.html .
COPY *.css .
COPY *.js .

# Expose port
EXPOSE 8080

# Run
CMD ["./fisherd"]
