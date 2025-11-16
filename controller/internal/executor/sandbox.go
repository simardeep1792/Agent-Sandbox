package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/agent-sandbox/controller/pkg/metrics"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

type SandboxExecutor struct {
	dynamicClient dynamic.Interface
	namespace     string
}

func NewSandboxExecutor(dynamicClient dynamic.Interface, namespace string) *SandboxExecutor {
	return &SandboxExecutor{
		dynamicClient: dynamicClient,
		namespace:     namespace,
	}
}

func (e *SandboxExecutor) Execute(ctx context.Context, executionID string, code string, timeoutSeconds int) (*ExecutionResult, error) {
	_, err := e.createSandboxClaim(ctx, executionID)
	if err != nil {
		return nil, fmt.Errorf("failed to create sandbox claim: %w", err)
	}
	defer e.deleteSandboxClaim(ctx, executionID)
	
	podIP, err := e.waitForSandboxReady(ctx, executionID)
	if err != nil {
		return nil, fmt.Errorf("sandbox not ready: %w", err)
	}
	
	metrics.ActiveSandboxes.Inc()
	defer metrics.ActiveSandboxes.Dec()
	
	result, err := e.executeInSandbox(ctx, podIP, code, timeoutSeconds)
	if err != nil {
		return nil, fmt.Errorf("execution failed: %w", err)
	}
	
	return result, nil
}

func (e *SandboxExecutor) createSandboxClaim(ctx context.Context, executionID string) (*unstructured.Unstructured, error) {
	start := time.Now()
	defer func() {
		metrics.SandboxCreationDuration.Observe(time.Since(start).Seconds())
	}()
	
	sandboxClaimGVR := schema.GroupVersionResource{
		Group:    "extensions.agents.x-k8s.io",
		Version:  "v1alpha1",
		Resource: "sandboxclaims",
	}
	
	sandboxClaim := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "extensions.agents.x-k8s.io/v1alpha1",
			"kind":       "SandboxClaim",
			"metadata": map[string]interface{}{
				"name":      executionID,
				"namespace": e.namespace,
			},
			"spec": map[string]interface{}{
				"sandboxTemplateRef": map[string]interface{}{
					"name": "python-executor",
				},
			},
		},
	}
	
	created, err := e.dynamicClient.Resource(sandboxClaimGVR).
		Namespace(e.namespace).
		Create(ctx, sandboxClaim, metav1.CreateOptions{})
	
	return created, err
}

func (e *SandboxExecutor) waitForSandboxReady(ctx context.Context, executionID string) (string, error) {
	sandboxGVR := schema.GroupVersionResource{
		Group:    "agents.x-k8s.io",
		Version:  "v1alpha1",
		Resource: "sandboxes",
	}
	
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	timeout := time.After(30 * time.Second)
	
	for {
		select {
		case <-ticker.C:
			sandbox, err := e.dynamicClient.Resource(sandboxGVR).
				Namespace(e.namespace).
				Get(ctx, executionID, metav1.GetOptions{})
			
			if err == nil {
				status, found, _ := unstructured.NestedString(sandbox.Object, "status", "phase")
				if found && status == "Ready" {
					podIP, _, _ := unstructured.NestedString(sandbox.Object, "status", "podIP")
					if podIP != "" {
						return podIP, nil
					}
				}
			}
		case <-timeout:
			return "", fmt.Errorf("timeout waiting for sandbox ready")
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func (e *SandboxExecutor) executeInSandbox(ctx context.Context, podIP string, code string, timeoutSeconds int) (*ExecutionResult, error) {
	url := fmt.Sprintf("http://%s:8000/execute", podIP)
	
	payload := map[string]interface{}{
		"code":            code,
		"timeout_seconds": timeoutSeconds,
	}
	
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{Timeout: time.Duration(timeoutSeconds+5) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sandbox returned status %d: %s", resp.StatusCode, string(body))
	}
	
	var result ExecutionResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	
	return &result, nil
}

func (e *SandboxExecutor) deleteSandboxClaim(ctx context.Context, executionID string) error {
	sandboxClaimGVR := schema.GroupVersionResource{
		Group:    "extensions.agents.x-k8s.io",
		Version:  "v1alpha1",
		Resource: "sandboxclaims",
	}
	
	return e.dynamicClient.Resource(sandboxClaimGVR).
		Namespace(e.namespace).
		Delete(context.Background(), executionID, metav1.DeleteOptions{})
}

type ExecutionResult struct {
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	ExitCode        int    `json:"exit_code"`
	ExecutionTimeMs int    `json:"execution_time_ms"`
}