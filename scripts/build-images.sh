#!/bin/bash
set -euo pipefail

PROJECT_ID="${PROJECT_ID:-steam-form-478400-u3}"
REGION="${REGION:-northamerica-northeast1}"
REGISTRY="${REGISTRY:-$REGION-docker.pkg.dev/$PROJECT_ID/agent-sandbox}"
VERSION="${VERSION:-latest}"

echo "Building and pushing container images to $REGISTRY"

# Configure Docker for Artifact Registry
gcloud auth configure-docker "$REGION-docker.pkg.dev"

# Build Python runtime
echo "Building Python runtime image..."
docker build -t "$REGISTRY/python-runtime:$VERSION" runtime/
docker push "$REGISTRY/python-runtime:$VERSION"

# Build API Gateway
echo "Building API Gateway image..."
docker build -t "$REGISTRY/api-gateway:$VERSION" -f - api/ <<EOF
FROM golang:1.21 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o api-gateway cmd/api/main.go

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /app/api-gateway /
USER nonroot:nonroot
ENTRYPOINT ["/api-gateway"]
EOF
docker push "$REGISTRY/api-gateway:$VERSION"

# Build Controller
echo "Building Controller image..."
docker build -t "$REGISTRY/execution-controller:$VERSION" -f - controller/ <<EOF
FROM golang:1.21 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o controller cmd/controller/main.go

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /app/controller /
USER nonroot:nonroot
ENTRYPOINT ["/controller"]
EOF
docker push "$REGISTRY/execution-controller:$VERSION"

echo "All images built and pushed successfully"