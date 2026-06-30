#!/bin/bash

# Sử dụng: ./get-digest.sh <image-name> <tag>
# Ví dụ: ./get-digest.sh myapp 123

REGISTRY="localhost:5000"

IMAGE_NAME="myapp"
TAG="$1"

DIGEST=$(curl -sI -H "Accept: application/vnd.docker.distribution.manifest.v2+json" \
  "http://$REGISTRY/v2/$IMAGE_NAME/manifests/$TAG" \
  | grep -i Docker-Content-Digest | awk '{print $2}' | tr -d '\r')

if [ -n "$DIGEST" ]; then
  echo "✅ Digest của $IMAGE_NAME:$TAG là:"
  echo "$DIGEST"
else
  echo "❌ Không tìm thấy digest cho $IMAGE_NAME:$TAG"
fi
