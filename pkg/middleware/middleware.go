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
)

// Metrics holds simple atomic counters for request statistics
var Metrics = struct {
	TotalRequests   atomic.Int64 // Total incoming requests
	SuccessRequests atomic.Int64 // 2xx status codes
	ClientErrors    atomic.Int64 // 4xx status codes
	ServerErrors    atomic.Int64 // 5xx status codes
}{}

// logger is a global logger with timestamp prefix
var logger = log.New(os.Stdout, "[HTTP] ", log.LstdFlags|log.Lmicroseconds)

// Context key for trace-id (avoid collision with other context values)
type contextKey string

const TraceIDKey contextKey = "trace-id"

// ResponseRecorder wraps http.ResponseWriter to capture status code and body size
type ResponseRecorder struct {
	http.ResponseWriter
	statusCode int
	bodySize   int
}

// NewResponseRecorder creates a new ResponseRecorder
func NewResponseRecorder(w http.ResponseWriter) *ResponseRecorder {
	return &ResponseRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

// WriteHeader captures the status code
func (rr *ResponseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

// Write captures the response body size
func (rr *ResponseRecorder) Write(b []byte) (int, error) {
	size, err := rr.ResponseWriter.Write(b)
	rr.bodySize += size
	return size, err
}

// UnifiedMiddleware is a single middleware for header setting, logging, metrics, panic recovery, and trace-id
func UnifiedMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// ------------------------------
			// Pre-request logic
			// ------------------------------
			startTime := time.Now()
			traceID := uuid.NewString() // Generate unique trace-id for tracing
			rr := NewResponseRecorder(w)

			// Set common headers (include trace-id)
			rr.Header().Set("Content-Type", "application/json; charset=utf-8")
			rr.Header().Set("X-Trace-ID", traceID) // Expose trace-id in response header
			rr.Header().Set("X-Server-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
			rr.Header().Set("Access-Control-Allow-Origin", "*")
			rr.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
			rr.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

			// Log incoming request with trace-id
			logger.Printf(
				"[TRACE-ID: %s] REQUEST | Method: %s | Path: %s | RemoteAddr: %s | UserAgent: %s",
				traceID,
				r.Method,
				r.URL.Path,
				r.RemoteAddr,
				r.UserAgent(),
			)

			// Increment metrics
			Metrics.TotalRequests.Add(1)

			// Add trace-id to context (pass to handlers/services/converters)
			ctx := context.WithValue(r.Context(), TraceIDKey, traceID)
			r = r.WithContext(ctx)

			// Panic recovery with trace-id
			defer func() {
				if err := recover(); err != nil {
					rr.statusCode = http.StatusInternalServerError
					rr.WriteHeader(http.StatusInternalServerError)
					_, _ = rr.Write([]byte(`{"error": "internal server error (panic recovered)", "trace-id": "` + traceID + `"}`))
					logger.Printf(
						"[TRACE-ID: %s] PANIC | Method: %s | Path: %s | Error: %v",
						traceID,
						r.Method,
						r.URL.Path,
						err,
					)
					Metrics.ServerErrors.Add(1)
				}
			}()

			// ------------------------------
			// Execute next handler
			// ------------------------------
			next.ServeHTTP(rr, r)

			// ------------------------------
			// Post-request logic
			// ------------------------------
			duration := time.Since(startTime)

			// Update metrics based on status code
			switch {
			case rr.statusCode >= 200 && rr.statusCode < 300:
				Metrics.SuccessRequests.Add(1)
			case rr.statusCode >= 400 && rr.statusCode < 500:
				Metrics.ClientErrors.Add(1)
			case rr.statusCode >= 500 && rr.statusCode < 600:
				Metrics.ServerErrors.Add(1)
			}

			// Log response with trace-id
			logger.Printf(
				"[TRACE-ID: %s] RESPONSE | Method: %s | Path: %s | Status: %d | BodySize: %d | Duration: %s",
				traceID,
				r.Method,
				r.URL.Path,
				rr.statusCode,
				rr.bodySize,
				duration,
			)
		})
	}
}

// GetTraceID retrieves trace-id from context (reusable utility)
func GetTraceID(ctx context.Context) string {
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok {
		return traceID
	}
	return "unknown-trace-id"
}
