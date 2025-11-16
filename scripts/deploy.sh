#!/bin/bash
set -euo pipefail

ENVIRONMENT="${1:-production}"
NAMESPACE="agent-sandbox"

echo "Deploying Agent Sandbox POC to $ENVIRONMENT"

# Ensure namespace exists
kubectl apply -f infra/base/namespace.yaml

# Deploy base resources
echo "Deploying base resources..."
kubectl apply -f infra/base/redis.yaml
kubectl apply -f infra/base/networkpolicy.yaml
kubectl apply -f infra/base/sandbox-template.yaml

# Wait for Redis to be ready
echo "Waiting for Redis..."
kubectl rollout status deployment/redis -n "$NAMESPACE"

# Deploy all services
echo "Deploying API Gateway..."
kubectl apply -f infra/base/api-gateway-deployment.yaml

echo "Deploying Execution Controller..."
kubectl apply -f infra/base/execution-controller-deployment.yaml

echo "Deploying Frontend..."
kubectl apply -f infra/base/frontend-deployment.yaml

# Create warm pool
kubectl apply -f infra/base/sandbox-warmpool.yaml

# Wait for deployments
echo "Waiting for deployments..."
kubectl rollout status deployment/api-gateway -n "$NAMESPACE"
kubectl rollout status deployment/execution-controller -n "$NAMESPACE"
kubectl rollout status deployment/frontend -n "$NAMESPACE"

# Get Load Balancer IPs
echo "Load Balancer Services:"
kubectl get services -n "$NAMESPACE" -o wide

echo "Deployment complete!"