package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type requestIDKey struct{}

type RequestMetadata struct {
	RequestID     string
	CorrelationID string
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if err := r.Context().Err(); err != nil {
			writeContextError(w, err)
			return
		}

		requestID := r.Header.Get("X-Request-ID")

		if !isSafeID(requestID) {
			requestID = uuid.NewString()
		}

		correlationID := r.Header.Get("X-Correlation-ID")

		if !isSafeID(correlationID) {
			correlationID = requestID
		}

		r.Header.Set("X-Request-ID", requestID)
		r.Header.Set("X-Correlation-ID", correlationID)

		w.Header().Set("X-Request-ID", requestID)
		w.Header().Set("X-Correlation-ID", correlationID)

		metadata := RequestMetadata{
			RequestID:     requestID,
			CorrelationID: correlationID,
		}

		ctx := context.WithValue(
			r.Context(),
			requestIDKey{},
			metadata,
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func MetadataFromContext(ctx context.Context) (RequestMetadata, bool) {
	metadata, ok := ctx.Value(requestIDKey{}).(RequestMetadata)
	return metadata, ok
}

func isSafeID(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}

	for _, r := range value {
		if (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '-' ||
			r == '_' ||
			r == '.' {
			continue
		}

		return false
	}

	return true
}