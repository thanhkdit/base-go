#!/bin/bash

# Remove old images, keep $KEEP images
# VD: ./scripts/registry/cleanup.sh

set -e

# ========== CẤU HÌNH ==========
KEEP=5
IMAGE_NAME="myapp"
REGISTRY="localhost:5000"
FULL_REPO="$REGISTRY/$IMAGE_NAME"
# ===============================

if [ -n "$1" ]; then
  KEEP="$1"
fi

echo "[CLEANUP] Giữ lại $KEEP versions gần nhất..."

echo "[INFO] Đang lấy danh sách tag từ registry..."
TAGS=($(curl -s "http://$REGISTRY/v2/$IMAGE_NAME/tags/list" \
  | jq -r '.tags[]' \
  | sort -r))

TOTAL=${#TAGS[@]}
if [[ "$TOTAL" -le "$KEEP" ]]; then
  echo "[INFO] Tổng số tag là $TOTAL. Không cần cleanup."
  exit 0
fi

# Danh sách tag giữ lại
KEPT_TAGS=("${TAGS[@]:0:$KEEP}")
TAGS_TO_DELETE=("${TAGS[@]:$KEEP}")

# Hiển thị
echo ""
echo "📌 Tổng số tag: $TOTAL"
echo "✅ Giữ lại $KEEP tag mới nhất:"
for tag in "${KEPT_TAGS[@]}"; do
  echo "   - $tag"
done

echo ""
echo "🗑️ Dự kiến xoá ${#TAGS_TO_DELETE[@]} tag cũ:"
for tag in "${TAGS_TO_DELETE[@]}"; do
  echo "   - $tag"
done

# Hỏi xác nhận
echo ""
read -p "👉 Bạn có chắc chắn muốn xoá các tag này? [y/N]: " CONFIRM
if [[ "$CONFIRM" != "y" && "$CONFIRM" != "Y" ]]; then
  echo "❌ Đã huỷ thao tác."
  exit 0
fi

# Tiến hành xoá
for TAG in "${TAGS_TO_DELETE[@]}"; do
  IMAGE="$FULL_REPO:$TAG"

  echo ""
  echo "[REMOVE] Xoá local image nếu có: $IMAGE"
  docker image rm -f "$IMAGE" 2>/dev/null || echo "⚠️ Không tìm thấy local image $IMAGE"

  echo "[REGISTRY] Lấy digest cho $IMAGE"
  DIGEST=$(curl -s -I -H "Accept: application/vnd.docker.distribution.manifest.v2+json" \
    "http://$REGISTRY/v2/$IMAGE_NAME/manifests/$TAG" \
    | grep -i Docker-Content-Digest | awk '{print $2}' | tr -d '\r')

  if [ -z "$DIGEST" ]; then
    echo "⚠️ Không tìm được digest cho tag $TAG. Bỏ qua."
    continue
  fi

  # Kiểm tra digest có còn dùng không
  DIGEST_IN_USE=false
  for kept_tag in "${KEPT_TAGS[@]}"; do
    kept_digest=$(curl -sI -H "Accept: application/vnd.docker.distribution.manifest.v2+json" \
      "http://$REGISTRY/v2/$IMAGE_NAME/manifests/$kept_tag" \
      | grep -i Docker-Content-Digest | awk '{print $2}' | tr -d '\r')
    if [[ "$DIGEST" == "$kept_digest" ]]; then
      DIGEST_IN_USE=true
      break
    fi
  done

  if [[ "$DIGEST_IN_USE" == "true" ]]; then
    echo "⚠️ Digest $DIGEST vẫn đang được dùng bởi tag khác. Bỏ qua xoá registry."
    continue
  fi

  echo "[REGISTRY] 🗑️ Xoá digest khỏi registry: $DIGEST"
  curl -s -X DELETE "http://$REGISTRY/v2/$IMAGE_NAME/manifests/$DIGEST" \
    && echo "✅ Đã xoá $IMAGE khỏi registry" \
    || echo "❌ Lỗi khi xoá $IMAGE khỏi registry"
done

echo ""
echo "[DONE] ✅ Đã cleanup xong."
