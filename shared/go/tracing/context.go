
package tracing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
)

type traceKey struct{}

func WithTraceID(
	ctx context.Context,
	id string,
) context.Context {
	return context.WithValue(ctx, traceKey{}, id)
}

func TraceID(ctx context.Context) string {
	id, _ := ctx.Value(traceKey{}).(string)
	return id
}

func NewTraceID() (string, error) {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}
