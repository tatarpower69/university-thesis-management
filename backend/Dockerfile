# Stage 1: Build binary
FROM golang:alpine AS builder

WORKDIR /app

# Copy dependency configs
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Compile static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/server ./cmd/server/main.go

# Stage 2: Minimal runtime image
FROM alpine:latest  

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Create upload directory
RUN mkdir -p /app/uploads

# Copy compiled binary
COPY --from=builder /app/server /app/server

EXPOSE 8080

ENTRYPOINT ["/app/server"]
