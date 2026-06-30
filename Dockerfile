# syntax=docker/dockerfile:1.5
# --- Stage 1: Build ---
FROM golang:1.24-alpine AS builder

# Cài các công cụ cần thiết
RUN apk update && apk add --no-cache git && rm -rf /var/cache/apk/*

# Thiết lập thư mục làm việc
WORKDIR /app

# Copy go.mod trước để tận dụng cache
COPY go.mod go.sum ./

# Use BuildKit
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy toàn bộ source code vào image
COPY . .

# Build binary
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -o ./build/api-server -buildvcs=false -ldflags="-s -w"

# --- Stage 2: Run ---
FROM alpine:3.21

# Tạo user mới, tránh dùng root để tăng bảo mật
RUN addgroup -S app && adduser -S app -G app
USER app

WORKDIR /app

# Copy binary từ builder stage
# Gán quyền sở hữu cho user không phải root
COPY --from=builder --chown=app:app /app/build/api-server ./api-server

# Khởi chạy ứng dụng
ENTRYPOINT ["./api-server"]
