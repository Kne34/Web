# Stage 1: Build the Go binary
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy dependency files first (cached if unchanged)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN go build -o main .

# ─────────────────────────────────────────────
# Stage 2: Minimal runtime image
# We don't need the full Go toolchain to RUN the app
FROM alpine:latest

WORKDIR /app

# Copy only the compiled binary from Stage 1
COPY --from=builder /app/main .

EXPOSE 8081

CMD ["./main"]