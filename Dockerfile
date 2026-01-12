FROM golang:1.21-alpine

WORKDIR /app

# Install Docker CLI and required dependencies
RUN apk add --no-cache \
    docker-cli \
    python3 \
    nodejs \
    npm \
    g++ \
    gcc \
    openjdk17 \
    git

# Copy go files
COPY . .

# Download dependencies
RUN go mod download

# Build the application
RUN go build -o code-runner .

EXPOSE 8080

CMD ["./code-runner"]
