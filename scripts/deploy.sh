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

# Deploy API Gateway
kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway
  namespace: $NAMESPACE
spec:
  replicas: 2
  selector:
    matchLabels:
      app: api-gateway
  template:
    metadata:
      labels:
        app: api-gateway
    spec:
      serviceAccountName: api-gateway
      containers:
      - name: api
        image: ${REGISTRY:-northamerica-northeast1-docker.pkg.dev/steam-form-478400-u3/agent-sandbox}/api-gateway:${VERSION:-latest}
        ports:
        - containerPort: 8080
        env:
        - name: REDIS_URL
          value: redis://redis-service:6379
        - name: API_KEY
          valueFrom:
            secretKeyRef:
              name: execution-service-config
              key: API_KEY
        resources:
          requests:
            cpu: 100m
            memory: 128Mi
          limits:
            cpu: 500m
            memory: 512Mi
---
apiVersion: v1
kind: Service
metadata:
  name: api-gateway
  namespace: $NAMESPACE
spec:
  selector:
    app: api-gateway
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: api-gateway
  namespace: $NAMESPACE
EOF

# Deploy Controller
kubectl apply -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: execution-controller
  namespace: $NAMESPACE
spec:
  replicas: 1
  selector:
    matchLabels:
      app: execution-controller
  template:
    metadata:
      labels:
        app: execution-controller
    spec:
      serviceAccountName: execution-controller
      containers:
      - name: controller
        image: ${REGISTRY:-northamerica-northeast1-docker.pkg.dev/steam-form-478400-u3/agent-sandbox}/execution-controller:${VERSION:-latest}
        ports:
        - containerPort: 8080
        env:
        - name: REDIS_URL
          value: redis://redis-service:6379
        - name: GCS_BUCKET
          valueFrom:
            secretKeyRef:
              name: execution-service-config
              key: GCS_BUCKET
        - name: NAMESPACE
          value: $NAMESPACE
        resources:
          requests:
            cpu: 200m
            memory: 256Mi
          limits:
            cpu: 1000m
            memory: 1Gi
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: execution-controller
  namespace: $NAMESPACE
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: execution-controller
  namespace: $NAMESPACE
rules:
- apiGroups: ["agentsandbox.io"]
  resources: ["sandboxes", "sandboxclaims"]
  verbs: ["get", "list", "watch", "create", "delete"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: execution-controller
  namespace: $NAMESPACE
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: execution-controller
subjects:
- kind: ServiceAccount
  name: execution-controller
  namespace: $NAMESPACE
EOF

# Create warm pool
kubectl apply -f infra/base/sandbox-warmpool.yaml

# Wait for deployments
echo "Waiting for deployments..."
kubectl rollout status deployment/api-gateway -n "$NAMESPACE"
kubectl rollout status deployment/execution-controller -n "$NAMESPACE"

# Get Load Balancer IP
echo "Waiting for Load Balancer IP..."
kubectl get service api-gateway -n "$NAMESPACE" -w

echo "Deployment complete!"