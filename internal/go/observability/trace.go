package observability

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
)

type traceContextKey struct{}

type TraceContext struct {
	TraceID         string
	ParentSpanID    string
	ProtocolVersion string
}

func TraceFromRequest(r *http.Request) TraceContext {
	traceparent := strings.TrimSpace(r.Header.Get("traceparent"))
	parts := strings.Split(traceparent, "-")
	trace := TraceContext{ProtocolVersion: strings.TrimSpace(r.Header.Get("X-Protocol-Version"))}
	if len(parts) == 4 {
		trace.TraceID = parts[1]
		trace.ParentSpanID = parts[2]
	}
	return trace
}

func WithTrace(ctx context.Context, trace TraceContext) context.Context {
	return context.WithValue(ctx, traceContextKey{}, trace)
}

func TraceFromContext(ctx context.Context) (TraceContext, bool) {
	trace, ok := ctx.Value(traceContextKey{}).(TraceContext)
	return trace, ok
}

func TracePropagation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trace := TraceFromRequest(r)
		if trace.TraceID == "" {
			trace.TraceID = randomID(16)
		}
		if trace.ParentSpanID == "" {
			trace.ParentSpanID = randomID(8)
		}
		w.Header().Set("traceparent", "00-"+trace.TraceID+"-"+trace.ParentSpanID+"-01")
		next.ServeHTTP(w, r.WithContext(WithTrace(r.Context(), trace)))
	})
}

func randomID(size int) string {
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return "0000000000000000"
	}
	return hex.EncodeToString(buffer)
}
