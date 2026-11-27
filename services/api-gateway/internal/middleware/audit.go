package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

type AuditLogger struct {
	logger *slog.Logger
}

func NewAuditLogger(logger *slog.Logger) *AuditLogger {
	if logger == nil {
		logger = slog.Default()
	}

	return &AuditLogger{
		logger: logger,
	}
}

func (a *AuditLogger) Middleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		start := time.Now()

		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		requestID := ""
		correlationID := ""

		if metadata, ok := MetadataFromContext(
			r.Context(),
		); ok {
			requestID = metadata.RequestID
			correlationID = metadata.CorrelationID
		}

		tenantID, _ := TenantIDFromContext(r.Context())
		if tenantID == "" {
			if claims, ok := ClaimsFromContext(r.Context()); ok && claims != nil {
				tenantID = claims.TenantID
			}
		}

		subject := ""

		if claims, ok := ClaimsFromContext(
			r.Context(),
		); ok && claims != nil {
			subject = claims.Subject
		}

		outcome := "success"
		if recorder.status >= http.StatusBadRequest {
			outcome = "error"
		}
		if err := r.Context().Err(); err != nil {
			outcome = "cancelled_or_timed_out"
		}

		a.logger.Info(
			"api request",
			"request_id", requestID,
			"correlation_id", correlationID,
			"tenant_id", tenantID,
			"subject", subject,
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"outcome", outcome,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.wroteHeader {
		return
	}

	r.status = status
	r.wroteHeader = true

	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(data []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	return r.ResponseWriter.Write(data)
}