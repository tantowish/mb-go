# Build HTTP server
build-http:
	go build -o bin/http_server ./cmd/http

# Run HTTP server
run-http: build-http
	./bin/http_server

# Build Docker
build-docker:
	docker-compose up --build