FROM golang:1.24 AS build

WORKDIR /app

# Copy go.mod first and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Install swag for OpenAPI docs
RUN go install github.com/swaggo/swag/cmd/swag@v1.16.3

# Copy the rest of the source code
COPY . .

# Generate Swagger docs (in container, not committed to git)
RUN swag init -g cmd/server/main.go -o api/docs

# Build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

EXPOSE 8080
CMD ["./server"]