# Build stage
FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o bin/http_server ./cmd/http

# Run stage
FROM alpine:3.18
WORKDIR /app

COPY --from=builder /app/bin/http_server ./bin/http_server
COPY --from=builder /app/.env ./.env

EXPOSE 8080

CMD ["./bin/http_server"]
