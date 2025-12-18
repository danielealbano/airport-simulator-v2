# Stage 1: Build Go binary
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Install git for go mod download (some deps may need it)
RUN apk add --no-cache git

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o train ./cmd/train

# Stage 2: Build frontend
FROM node:22-alpine AS frontend

WORKDIR /build/web

# Copy package files first for better layer caching
COPY web/package.json web/package-lock.json ./
RUN npm ci

# Copy frontend source and build
COPY web/ ./
RUN npm run build

# Stage 3: Runtime (distroless)
FROM gcr.io/distroless/static-debian12

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/train ./train

# Copy static files from frontend build
COPY --from=frontend /build/web/dist ./web/dist

# Expose visualization port
EXPOSE 8080

# Default: run training with visualization enabled
ENTRYPOINT ["/app/train"]
CMD ["--viz", "--viz-port=8080", "--episodes=100", "--agents=32"]

