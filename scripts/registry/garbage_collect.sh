#!/bin/bash

# Remove image that marked dangling (deleted) in storage.
# VD: ./scripts/registry/garbage_collect.sh

set -e

REGISTRY_NAME="local-registry"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$SCRIPT_DIR/../.."

CONFIG_DIR="$PROJECT_ROOT/config_yml/registry"
CONFIG_RW="$CONFIG_DIR/config-readwrite.yml"
CONFIG_RO="$CONFIG_DIR/config-readonly.yml"
CONFIG_LINK="$CONFIG_DIR/registry-config.yml"

cd "$PROJECT_ROOT"

echo "=== [1] Switching registry to READ-ONLY mode..."
cp -f "$CONFIG_RO" "$CONFIG_LINK"
docker-compose restart "$REGISTRY_NAME"

echo "Waiting for registry to restart..."
sleep 3

echo "=== [2] Running garbage collection..."
docker exec "$REGISTRY_NAME" registry garbage-collect /etc/docker/registry/config.yml

echo "=== [3] Switching registry back to READ-WRITE mode..."
cp -f "$CONFIG_RW" "$CONFIG_LINK"
docker-compose restart "$REGISTRY_NAME"

echo "=== [4] Done. Registry is now back to normal mode."
