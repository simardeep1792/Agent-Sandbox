#!/bin/bash
set -euo pipefail

PROJECT_ID="${PROJECT_ID:-steam-form-478400-u3}"
REGION="${REGION:-northamerica-northeast1}"
CLUSTER_NAME="${CLUSTER_NAME:-autopilot-cluster-1}"

echo "Setting up GKE cluster for Agent Sandbox POC"

# Get cluster credentials
gcloud container clusters get-credentials "$CLUSTER_NAME" \
  --region "$REGION" \
  --project "$PROJECT_ID"

# Install Agent Sandbox CRDs and controller
echo "Installing Agent Sandbox controller..."
kubectl apply -f https://github.com/kubernetes-sigs/agent-sandbox/releases/latest/download/agent-sandbox.yaml

# Wait for CRDs to be ready
echo "Waiting for Agent Sandbox CRDs..."
kubectl wait --for=condition=Established --timeout=60s \
  crd/sandboxes.agentsandbox.io \
  crd/sandboxclaims.agentsandbox.io \
  crd/sandboxtemplates.agentsandbox.io \
  crd/sandboxwarmpools.agentsandbox.io

# Create namespace
kubectl apply -f infra/base/namespace.yaml

echo "Cluster setup complete"