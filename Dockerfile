# Build stage
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download
 
# Copy backend source
COPY . .

# Build Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/api

# Runtime stage
FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./server"]
