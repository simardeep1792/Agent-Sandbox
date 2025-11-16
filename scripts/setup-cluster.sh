#!/bin/bash
set -euo pipefail

PROJECT_ID="${PROJECT_ID:-steam-form-478400-u3}"
REGION="${REGION:-us-central1}"
CLUSTER_NAME="${CLUSTER_NAME:-k8s-cluster}"

echo "Setting up GKE cluster for Agent Sandbox POC"

# Get cluster credentials
gcloud container clusters get-credentials "$CLUSTER_NAME" \
  --region "$REGION" \
  --project "$PROJECT_ID"

# Install Agent Sandbox CRDs and controller
echo "Installing Agent Sandbox controller..."
kubectl apply -f https://github.com/kubernetes-sigs/agent-sandbox/releases/download/v0.1.0/manifest.yaml

# Install extensions (includes warm pools support)
echo "Installing Agent Sandbox extensions..."
kubectl apply -f https://github.com/kubernetes-sigs/agent-sandbox/releases/download/v0.1.0/extensions.yaml

# Wait for CRDs to be ready
echo "Waiting for Agent Sandbox CRDs..."
kubectl wait --for=condition=Established --timeout=60s \
  crd/sandboxes.agents.x-k8s.io \
  crd/sandboxclaims.extensions.agents.x-k8s.io \
  crd/sandboxtemplates.extensions.agents.x-k8s.io \
  crd/sandboxwarmpools.extensions.agents.x-k8s.io

# Create namespace
kubectl apply -f infra/base/namespace.yaml

echo "Cluster setup complete"