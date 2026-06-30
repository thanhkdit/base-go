#!/bin/bash

# Sử dụng: ./remove_registry.sh tag1 tag2 tag3
# Ví dụ:   ./remove_registry.sh 20250519094147 20250519094148

REGISTRY="localhost:5000"
IMAGE="myapp"

if [ $# -eq 0 ]; then
  echo "❌ Bạn chưa truyền bất kỳ tag nào. Ví dụ:"
  echo "   ./remove_registry.sh 20250519094147 20250519094148"
  exit 1
fi

TAGS=("$@")  # Gán toàn bộ đối số vào mảng TAGS

for TAG in "${TAGS[@]}"; do
  echo "[INFO] Xử lý tag: $TAG"

  DIGEST=$(curl -s -I -H "Accept: application/vnd.docker.distribution.manifest.v2+json" \
    "http://$REGISTRY/v2/$IMAGE/manifests/$TAG" \
    | grep -i Docker-Content-Digest | awk '{print $2}' | tr -d '\r')

  echo "DEBUG: Digest = '$DIGEST'"

  if [ -z "$DIGEST" ]; then
    echo "❌ Không tìm thấy digest cho $IMAGE:$TAG"
    continue
  fi

  echo "[DELETE] Xoá $IMAGE:$TAG (digest: $DIGEST)"
  curl -s -X DELETE "http://$REGISTRY/v2/$IMAGE/manifests/${DIGEST}" \
    && echo "✅ Đã xoá $TAG" || echo "❌ Lỗi khi xoá $TAG"
done
