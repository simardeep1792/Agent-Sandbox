.PHONY: setup build deploy test clean

PROJECT_ID ?= steam-form-478400-u3
REGION ?= northamerica-northeast1
REGISTRY ?= $(REGION)-docker.pkg.dev/$(PROJECT_ID)/agent-sandbox
VERSION ?= latest

setup:
	./scripts/setup-cluster.sh

build:
	./scripts/build-images.sh

deploy:
	./scripts/deploy.sh production

test:
	cd api && go test ./...
	cd controller && go test ./...
	cd runtime && python -m pytest

test-e2e:
	./scripts/test-execution.sh

clean:
	kubectl delete namespace agent-sandbox --ignore-not-found=true
	kubectl delete crd sandboxes.agentsandbox.io sandboxclaims.agentsandbox.io sandboxtemplates.agentsandbox.io sandboxwarmpools.agentsandbox.io --ignore-not-found=true

logs-api:
	kubectl logs -n agent-sandbox -l app=api-gateway -f

logs-controller:
	kubectl logs -n agent-sandbox -l app=execution-controller -f

port-forward:
	kubectl port-forward -n agent-sandbox svc/api-gateway 8080:80