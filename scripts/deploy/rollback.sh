#!/bin/bash

# Rollback to to version.
# VD: ./scripts/deploy/rollback.sh, ./scripts/deploy/rollback.sh 20250519113923

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
HISTORY_FILE="$SCRIPT_DIR/deploy_history.txt"
IMAGE_NAME="myapp"

# --- 1. Nếu truyền vào 1 tham số → rollback theo tag đó ---
if [ -n "$1" ]; then
  ROLLBACK_TAG="$1"
  echo "[ROLLBACK] Đang rollback về phiên bản chỉ định: $ROLLBACK_TAG"
else
  # --- 2. Không có tham số → rollback về phiên bản trước đó ---
  if [ ! -f "$HISTORY_FILE" ]; then
    echo "[ERROR] Không tìm thấy file lịch sử: $HISTORY_FILE"
    exit 1
  fi

  # Lấy 2 dòng cuối và chọn dòng trước đó
  ROLLBACK_LINE=$(tail -n 2 "$HISTORY_FILE" | head -n 1)

  if [ -z "$ROLLBACK_LINE" ]; then
    echo "[ERROR] Không tìm thấy phiên bản trước đó để rollback."
    exit 1
  fi

  # Trích xuất đúng TAG bằng regex
  ROLLBACK_TAG=$(echo "$ROLLBACK_LINE" | sed -E "s/.*$IMAGE_NAME:([0-9]+) at.*/\1/")
  echo "[ROLLBACK] Đang rollback về phiên bản trước đó: $ROLLBACK_TAG"
fi

export APP_IMAGE_TAG="$ROLLBACK_TAG"

# --- 3. Triển khai lại ---
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

echo "[DONE] Đã rollback về phiên bản: $APP_IMAGE_TAG"
