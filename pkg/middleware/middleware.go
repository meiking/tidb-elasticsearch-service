package middleware

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"sync/atomic"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Prometheus metrics definition
var (
	// apiRequestTotal: Total requests per (method + path)
	apiRequestTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "tidb_es_api_requests_total",
			Help: "Total number of API requests by method and path",
		},
		[]string{"method", "path"},
	)

	// apiResponseDuration: Response time per (method + path) (unit: seconds)
	apiResponseDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "tidb_es_api_response_duration_seconds",
			Help:    "API response duration in seconds by method and path",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 15), // 1ms ~ 8s
		},
		[]string{"method", "path"},
	)

	// apiResponseStatusTotal: Response status codes per (method + path + status)
	apiResponseStatusTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "tidb_es_api_response_status_total",
			Help: "Total number of API responses by method, path and status code",
		},
		[]string{"method", "path", "status_code"},
	)
)

// Legacy atomic metrics (complementary to Prometheus)
var Metrics = struct {
	TotalRequests   atomic.Int64
	SuccessRequests atomic.Int64
	ClientErrors    atomic.Int64
	ServerErrors    atomic.Int64
}{}

var logger = log.New(os.Stdout, "[HTTP] ", log.LstdFlags|log.Lmicroseconds)

type contextKey string

const TraceIDKey contextKey = "trace-id"

// ResponseRecorder wraps http.ResponseWriter to capture status code/body size
type ResponseRecorder struct {
	http.ResponseWriter
	statusCode int
	bodySize   int
}

func NewResponseRecorder(w http.ResponseWriter) *ResponseRecorder {
	return &ResponseRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (rr *ResponseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

func (rr *ResponseRecorder) Write(b []byte) (int, error) {
	size, err := rr.ResponseWriter.Write(b)
	rr.bodySize += size
	return size, err
}

// UnifiedMiddleware: All-in-one middleware (logging + metrics + trace-id + recovery)
func UnifiedMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Pre-request: Init trace-id, metrics labels, start time
			startTime := time.Now()
			traceID := uuid.NewString()
			rr := NewResponseRecorder(w)

			// Get route template (e.g., "/{index}/_search") instead of raw path
			path := "unknown"
			if route := mux.CurrentRoute(r); route != nil {
				if tmpl, err := route.GetPathTemplate(); err == nil {
					path = tmpl
				}
			}
			method := r.Method

			// Set response headers
			rr.Header().Set("Content-Type", "application/json; charset=utf-8")
			rr.Header().Set("X-Trace-ID", traceID)
			rr.Header().Set("X-Server-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
			rr.Header().Set("Access-Control-Allow-Origin", "*")
			rr.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET")
			rr.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

			// Log request + increment total requests metric
			logger.Printf("[TRACE-ID: %s] REQUEST | Method: %s | Path: %s ? %s | RemoteAddr: %s", traceID, method, path, r.RequestURI, r.RemoteAddr)
			apiRequestTotal.WithLabelValues(method, path).Inc()
			Metrics.TotalRequests.Add(1)

			// Add trace-id to context
			ctx := context.WithValue(r.Context(), TraceIDKey, traceID)
			r = r.WithContext(ctx)

			// Panic recovery
			defer func() {
				if err := recover(); err != nil {
					rr.statusCode = http.StatusInternalServerError
					rr.WriteHeader(http.StatusInternalServerError)
					_, _ = rr.Write([]byte(`{"error": "internal server error", "trace-id": "` + traceID + `"}`))
					logger.Printf("[TRACE-ID: %s] PANIC | Method: %s | Path: %s | Error: %v", traceID, method, path, err)
					apiResponseStatusTotal.WithLabelValues(method, path, strconv.Itoa(rr.statusCode)).Inc()
					Metrics.ServerErrors.Add(1)
				}
			}()

			// Execute handler
			next.ServeHTTP(rr, r)

			// Post-request: Update duration + status metrics
			duration := time.Since(startTime).Seconds()
			statusCode := strconv.Itoa(rr.statusCode)

			// Update Prometheus metrics
			apiResponseDuration.WithLabelValues(method, path).Observe(duration)
			apiResponseStatusTotal.WithLabelValues(method, path, statusCode).Inc()

			// Update legacy metrics
			switch {
			case rr.statusCode >= 200 && rr.statusCode < 300:
				Metrics.SuccessRequests.Add(1)
			case rr.statusCode >= 400 && rr.statusCode < 500:
				Metrics.ClientErrors.Add(1)
			case rr.statusCode >= 500 && rr.statusCode < 600:
				Metrics.ServerErrors.Add(1)
			}

			// Log response
			logger.Printf("[TRACE-ID: %s] RESPONSE | Method: %s | Path: %s | Status: %d | Duration: %.3fs | BodySize: %d",
				traceID, method, path, rr.statusCode, duration, rr.bodySize)
		})
	}
}

// GetTraceID: Retrieve trace-id from context
func GetTraceID(ctx context.Context) string {
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok {
		return traceID
	}
	return "unknown-trace-id"
}
