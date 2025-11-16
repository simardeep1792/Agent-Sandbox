package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/agent-sandbox/controller/pkg/models"
	"github.com/agent-sandbox/controller/internal/executor"
	"github.com/agent-sandbox/controller/internal/storage"
	"github.com/agent-sandbox/controller/pkg/metrics"
	"github.com/redis/go-redis/v9"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
)

func main() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}
	
	gcsBucket := os.Getenv("GCS_BUCKET")
	if gcsBucket == "" {
		log.Fatal("GCS_BUCKET environment variable required")
	}
	
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = "agent-sandbox"
	}

	// Redis client
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("Failed to parse Redis URL: %v", err)
	}
	redisClient := redis.NewClient(opt)
	defer redisClient.Close()
	
	// GCS storage
	gcsStorage, err := storage.NewGCSStorage(gcsBucket)
	if err != nil {
		log.Fatalf("Failed to create GCS storage: %v", err)
	}
	defer gcsStorage.Close()
	
	// Kubernetes client
	config, err := rest.InClusterConfig()
	if err != nil {
		log.Fatalf("Failed to get in-cluster config: %v", err)
	}
	
	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		log.Fatalf("Failed to create dynamic client: %v", err)
	}
	
	sandboxExecutor := executor.NewSandboxExecutor(dynamicClient, namespace)

	// Metrics server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("ok"))
		})
		log.Println("Metrics server starting on :8080")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Printf("Metrics server error: %v", err)
		}
	}()

	// Main processing loop
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go processQueue(ctx, redisClient, sandboxExecutor, gcsStorage)

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down gracefully...")
	cancel()
	time.Sleep(5 * time.Second)
	log.Println("Controller stopped")
}

func processQueue(ctx context.Context, redisClient *redis.Client, sandboxExecutor *executor.SandboxExecutor, gcsStorage *storage.GCSStorage) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			result, err := redisClient.BRPop(ctx, 5*time.Second, "execution:queue").Result()
			if err == redis.Nil {
				continue
			}
			if err != nil {
				log.Printf("Failed to dequeue: %v", err)
				time.Sleep(1 * time.Second)
				continue
			}

			var execution models.Execution
			if err := json.Unmarshal([]byte(result[1]), &execution); err != nil {
				log.Printf("Failed to unmarshal execution: %v", err)
				continue
			}

			go processExecution(ctx, &execution, redisClient, sandboxExecutor, gcsStorage)
		}
	}
}

func processExecution(ctx context.Context, execution *models.Execution, redisClient *redis.Client, sandboxExecutor *executor.SandboxExecutor, gcsStorage *storage.GCSStorage) {
	log.Printf("Processing execution %s", execution.ID)
	start := time.Now()
	
	// Update status to running
	execution.Status = models.StatusRunning
	now := time.Now()
	execution.StartedAt = &now
	updateExecution(ctx, redisClient, execution)
	
	// Execute in sandbox
	execCtx, cancel := context.WithTimeout(ctx, time.Duration(execution.TimeoutSeconds+10)*time.Second)
	defer cancel()
	
	result, err := sandboxExecutor.Execute(execCtx, execution.ID, execution.Code, execution.TimeoutSeconds)
	
	completed := time.Now()
	execution.CompletedAt = &completed
	
	if err != nil {
		if execCtx.Err() == context.DeadlineExceeded {
			execution.Status = models.StatusTimeout
		} else {
			execution.Status = models.StatusFailed
		}
		execution.Stderr = err.Error()
		metrics.ExecutionsTotal.WithLabelValues(string(execution.Status)).Inc()
	} else {
		execution.Status = models.StatusCompleted
		execution.Stdout = result.Stdout
		execution.Stderr = result.Stderr
		execution.ExitCode = &result.ExitCode
		execution.ExecutionTimeMs = &result.ExecutionTimeMs
		metrics.ExecutionsTotal.WithLabelValues("completed").Inc()
		
		// Store detailed result in GCS
		if err := gcsStorage.StoreResult(ctx, execution.ID, result); err != nil {
			log.Printf("Failed to store result in GCS: %v", err)
		}
	}
	
	metrics.ExecutionDuration.WithLabelValues(string(execution.Status)).Observe(time.Since(start).Seconds())
	updateExecution(ctx, redisClient, execution)
	
	log.Printf("Execution %s completed with status %s", execution.ID, execution.Status)
}

func updateExecution(ctx context.Context, redisClient *redis.Client, execution *models.Execution) {
	data, err := json.Marshal(execution)
	if err != nil {
		log.Printf("Failed to marshal execution: %v", err)
		return
	}
	
	key := "execution:" + execution.ID
	if err := redisClient.Set(ctx, key, data, 1*time.Hour).Err(); err != nil {
		log.Printf("Failed to update execution: %v", err)
	}
}