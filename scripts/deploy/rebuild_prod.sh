#!/bin/bash

# Deploy new code.
# VD: ./scripts/deploy/deploy.sh

set -e  # Dừng ngay nếu có lỗi

# ======== CẤU HÌNH =========
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REGISTRY="localhost:5000"
IMAGE_NAME="myapp"
APP_PORT="8080"  # hoặc cổng mà app của bạn expose
# ============================

# Gán TAG theo timestamp
TIMESTAMP=$(date +%Y%m%d%H%M%S)
FULL_TAG="$REGISTRY/$IMAGE_NAME:$TIMESTAMP"

# Export biến môi trường cho docker-compose
export APP_IMAGE_TAG=$TIMESTAMP

echo "[BUILD] Building Docker image: $FULL_TAG"
docker build -t "$FULL_TAG" .

echo "[PUSH] Pushing image to local registry..."
docker push "$FULL_TAG"

# Lưu tag vào lịch sử
echo "Deployed: $FULL_TAG at $(date)" >> "$SCRIPT_DIR/deploy_history.txt"

echo "[DEPLOY] Deploying with docker-compose..."
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

echo "[CLEAN] Prune image..."
docker image prune -f

echo "[DONE] Deployed version: $FULL_TAG"
