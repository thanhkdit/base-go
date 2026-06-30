#!/bin/bash

echo "[START] Docker cleanup at $(date)"

# Dọn cache buildkit (Go cache)
docker builder prune -f

# (Tuỳ chọn) Dọn volume không còn gắn container nào
# docker volume prune -f

echo "[INFO] Running registry cleanup script..."
DIR="$(cd "$(dirname "$0")" && pwd)"
if [ -f "$DIR/../registry/cleanup.sh" ]; then
    "$DIR/../registry/cleanup.sh"
else
    echo "⚠️ [WARNING] registry/cleanup.sh not found!"
fi

echo "[INFO] Running registry garbage collect script..."
if [ -f "$DIR/../registry/garbage_collect.sh" ]; then
    "$DIR/../registry/garbage_collect.sh"
else
    echo "⚠️ [WARNING] registry/garbage_collect.sh not found!"
fi

echo "✅ [DONE] Docker cleanup at $(date)"
