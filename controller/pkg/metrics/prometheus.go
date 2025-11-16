package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	ExecutionsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "executions_total",
		Help: "Total number of executions processed",
	}, []string{"status"})

	ExecutionDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "execution_duration_seconds",
		Help:    "Duration of executions in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"status"})

	SandboxCreationDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "sandbox_creation_duration_seconds",
		Help:    "Duration of sandbox creation in seconds",
		Buckets: prometheus.DefBuckets,
	})

	ActiveSandboxes = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "active_sandboxes",
		Help: "Number of active sandboxes",
	})
)