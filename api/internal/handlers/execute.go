package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/agent-sandbox/api/internal/queue"
	"github.com/agent-sandbox/api/pkg/models"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type ExecuteHandler struct {
	queue *queue.RedisQueue
}

func NewExecuteHandler(queue *queue.RedisQueue) *ExecuteHandler {
	return &ExecuteHandler{queue: queue}
}

func (h *ExecuteHandler) HandleExecute(w http.ResponseWriter, r *http.Request) {
	var req models.ExecutionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	if len(req.Code) == 0 || len(req.Code) > 100000 {
		http.Error(w, "Code must be between 1 and 100000 characters", http.StatusBadRequest)
		return
	}
	
	if req.TimeoutSeconds <= 0 || req.TimeoutSeconds > 60 {
		req.TimeoutSeconds = 30
	}
	
	// Generate DNS-compatible ID (prefix with 'exec' + lowercase UUID)
	// DNS-1035 requires names to start with alphabetic character
	executionID := "exec-" + strings.ToLower(uuid.New().String())
	
	execution := &models.Execution{
		ID:             executionID,
		Status:         models.StatusPending,
		Code:           req.Code,
		TimeoutSeconds: req.TimeoutSeconds,
		CreatedAt:      time.Now(),
	}
	
	if err := h.queue.StoreExecution(r.Context(), execution); err != nil {
		http.Error(w, "Failed to store execution", http.StatusInternalServerError)
		return
	}
	
	if err := h.queue.Enqueue(r.Context(), execution); err != nil {
		http.Error(w, "Failed to enqueue execution", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"id":     execution.ID,
		"status": string(execution.Status),
	})
}

func (h *ExecuteHandler) HandleStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	
	execution, err := h.queue.GetExecution(r.Context(), id)
	if err != nil {
		http.Error(w, "Failed to retrieve execution", http.StatusInternalServerError)
		return
	}
	
	if execution == nil {
		http.Error(w, "Execution not found", http.StatusNotFound)
		return
	}
	
	response := map[string]interface{}{
		"id":              execution.ID,
		"status":          execution.Status,
		"created_at":      execution.CreatedAt,
		"timeout_seconds": execution.TimeoutSeconds,
	}
	
	if execution.StartedAt != nil {
		response["started_at"] = execution.StartedAt
	}
	if execution.CompletedAt != nil {
		response["completed_at"] = execution.CompletedAt
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *ExecuteHandler) HandleResult(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	
	execution, err := h.queue.GetExecution(r.Context(), id)
	if err != nil {
		http.Error(w, "Failed to retrieve execution", http.StatusInternalServerError)
		return
	}
	
	if execution == nil {
		http.Error(w, "Execution not found", http.StatusNotFound)
		return
	}
	
	if execution.Status != models.StatusCompleted && execution.Status != models.StatusFailed && execution.Status != models.StatusTimeout {
		http.Error(w, "Execution not completed", http.StatusBadRequest)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(execution)
}