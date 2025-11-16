# Agent Sandbox POC: Secure Code Execution Service

## Overview

This POC demonstrates a production-grade code execution service built on Google's Agent Sandbox for GKE. The system accepts untrusted Python code via REST API, executes it in strongly isolated environments using gVisor, and returns results with comprehensive security controls.

The implementation showcases how Agent Sandbox's Kubernetes CRDs enable secure, stateful, singleton workloads ideal for running AI agent code or other untrusted computation at scale.

## Architecture

### Components

**API Gateway** (Go)
- REST API accepting code execution requests at `/v1/execute`
- Request validation, rate limiting, and API key authentication
- Publishes execution jobs to Redis queue
- Provides status polling and result retrieval endpoints

**Execution Controller** (Go)
- Consumes execution requests from Redis queue
- Manages Agent Sandbox lifecycle via SandboxClaim resources
- Enforces timeouts and resource limits
- Stores execution results in Google Cloud Storage

**Sandbox Runtime** (Python)
- Minimal FastAPI server exposing `/execute` endpoint
- Runs inside gVisor-isolated sandbox pods
- Restricted Python environment with limited imports
- Structured logging and resource profiling

**Infrastructure**
- Redis for job queueing with persistence
- Google Cloud Storage for result storage
- Prometheus metrics and structured logging
- Network policies for complete sandbox isolation

### Data Flow

1. Client submits code to API Gateway
2. Request validated and queued in Redis
3. Controller creates SandboxClaim for execution
4. Agent Sandbox provisions isolated pod with gVisor
5. Controller sends code to sandbox runtime
6. Results collected and stored in GCS
7. Client retrieves results via API

## Security and Isolation

### What This POC Demonstrates

- **Container escape prevention** via gVisor kernel isolation
- **Resource exhaustion protection** through Kubernetes limits
- **Network isolation** with deny-all policies
- **Ephemeral execution** with no persistence between runs
- **Audit trail** via structured logging and metrics
- **Multi-tenancy** with strong workload isolation

### Explicit Security Boundaries

This POC does NOT protect against:
- Kernel vulnerabilities in gVisor itself
- Hardware side-channel attacks (Spectre/Meltdown)
- API-level DDoS (use Cloud Armor in production)
- Supply chain attacks in base images

## Prerequisites

- GKE cluster with Workload Identity enabled
- kubectl and gcloud CLI configured
- Google Artifact Registry repository
- Google Cloud Storage bucket for results
- Redis instance (or deploy included manifest)

## Setup Instructions

### 1. Configure GKE Credentials

```bash
gcloud container clusters get-credentials k8s-cluster \
  --region us-central1 \
  --project steam-form-478400-u3
```

### 2. Install Agent Sandbox Controller

```bash
kubectl apply -f https://github.com/kubernetes-sigs/agent-sandbox/releases/latest/download/agent-sandbox.yaml
```

### 3. Build and Push Images

```bash
export PROJECT_ID=steam-form-478400-u3
export REGION=us-central1
./scripts/build-images.sh
```

### 4. Configure Environment

Create `infra/overlays/production/secrets.yaml`:
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: execution-service-config
  namespace: agent-sandbox
stringData:
  REDIS_URL: "redis://redis-service:6379"
  GCS_BUCKET: "your-results-bucket"
  API_KEY: "your-api-key"
```

### 5. Deploy Services

```bash
./scripts/deploy.sh production
```

## Running an Execution

### Submit Code

```bash
curl -X POST https://YOUR_INGRESS_IP/v1/execute \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "import sys\nprint(\"Python version:\", sys.version)\nresult = sum(range(1000000))\nprint(\"Sum:\", result)",
    "timeout_seconds": 30
  }'
```

### Check Status

```bash
curl https://YOUR_INGRESS_IP/v1/execute/EXECUTION_ID/status \
  -H "Authorization: Bearer YOUR_API_KEY"
```

### Retrieve Results

```bash
curl https://YOUR_INGRESS_IP/v1/execute/EXECUTION_ID/result \
  -H "Authorization: Bearer YOUR_API_KEY"
```

## Monitoring

- Prometheus metrics available at `:8080/metrics` on all services
- Grafana dashboards in `infra/monitoring/`
- Structured logs query:
  ```
  resource.type="k8s_container"
  resource.labels.namespace_name="agent-sandbox"
  jsonPayload.execution_id="EXECUTION_ID"
  ```

## Clean Up

```bash
kubectl delete namespace agent-sandbox
kubectl delete crd sandboxes.agents.x-k8s.io sandboxclaims.extensions.agents.x-k8s.io sandboxtemplates.extensions.agents.x-k8s.io sandboxwarmpools.extensions.agents.x-k8s.io
```

## Development

### Local Testing

```bash
# Start local Redis
docker run -d -p 6379:6379 redis:7-alpine

# Run API Gateway
cd api && go run cmd/api/main.go

# Run Controller
cd controller && go run cmd/controller/main.go

# Test execution
./scripts/test-execution.sh
```

### Running Tests

```bash
make test        # Unit tests
make test-e2e    # Integration tests
make test-load   # Load tests
```

## Production Considerations

1. **Scaling**: Adjust SandboxWarmPool size based on load patterns
2. **Monitoring**: Enable GKE workload metrics and configure alerts
3. **Security**: Implement Cloud Armor rules and IAM policies
4. **Cost**: Use preemptible nodes for sandbox workloads
5. **Compliance**: Enable audit logging and implement retention policies

## References

- [Agent Sandbox Documentation](https://github.com/kubernetes-sigs/agent-sandbox)
- [GKE Agent Sandbox Guide](https://cloud.google.com/kubernetes-engine/docs/how-to/agent-sandbox)
- [gVisor Documentation](https://gvisor.dev/docs/)