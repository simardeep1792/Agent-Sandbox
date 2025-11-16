#!/bin/bash
set -euo pipefail

PROJECT_ID="${PROJECT_ID:-steam-form-478400-u3}"
REGION="${REGION:-us-central1}"
REGISTRY="${REGISTRY:-$REGION-docker.pkg.dev/$PROJECT_ID/agent-sandbox}"
VERSION="${VERSION:-latest}"

echo "Building and pushing container images to $REGISTRY"

# Configure Docker for Artifact Registry
gcloud auth configure-docker "$REGION-docker.pkg.dev"

# Create buildx builder for multi-platform builds
docker buildx create --name multiarch --use --bootstrap 2>/dev/null || docker buildx use multiarch

# Build Python runtime
echo "Building Python runtime image..."
docker buildx build --platform linux/amd64,linux/arm64 \
  -t "$REGISTRY/python-runtime:$VERSION" \
  --push runtime/

# Build API Gateway
echo "Building API Gateway image..."
docker buildx build --platform linux/amd64,linux/arm64 \
  -t "$REGISTRY/api-gateway:$VERSION" \
  --push api/

# Build Controller
echo "Building Controller image..."
docker buildx build --platform linux/amd64,linux/arm64 \
  -t "$REGISTRY/execution-controller:$VERSION" \
  --push controller/

# Build Frontend
echo "Building Frontend image..."
docker buildx build --platform linux/amd64,linux/arm64 \
  -t "$REGISTRY/frontend:$VERSION" \
  --push frontend/

echo "All images built and pushed successfully"