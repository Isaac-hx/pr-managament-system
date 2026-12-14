# ==============================================================================
# Multi-stage Production Dockerfile
# Stage 1: Build binary secara terisolasi dengan optimasi ukuran
# Stage 2: Minimal Distroless / Alpine Image (aman & ringan, < 25MB)
# ==============================================================================

# Stage 1: Builder
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install git and certs (dibutuhkan untuk fetch vendor/modules)
RUN apk add --no-cache git ca-certificates tzdata

# Cache dependency layer
COPY go.mod go.sum ./
RUN go mod download

# Salin source code
COPY . .

# Build binary dengan flag produksi:
# -ldflags="-w -s" untuk membuang simbol debug & DWARF table (memperkecil ukuran biner hingga 40%)
# CGO_ENABLED=0 untuk membuat static binary tanpa ketergantungan library C host
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/url-shortener \
    ./cmd/api

# Stage 2: Minimal Runtime Runner
FROM alpine:3.20

WORKDIR /app

# Tambahkan CA certs agar koneksi HTTPS keluar tetap terverifikasi
RUN apk --no-cache add ca-certificates tzdata

# Buat non-root user demi standar keamanan container OCI
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

# Salin biner dari builder stage
COPY --from=builder /app/bin/url-shortener /app/url-shortener
COPY --from=builder /app/migrations /app/migrations

# Expose HTTP port
EXPOSE 8080

# Jalankan server
ENTRYPOINT ["/app/url-shortener"]
