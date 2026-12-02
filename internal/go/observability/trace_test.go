package observability

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTracePropagationPreservesIncomingTraceAndProtocol(t *testing.T) {
	var got TraceContext
	handler := TracePropagation(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = TraceFromContext(r.Context())
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	request.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	request.Header.Set("X-Protocol-Version", "v1")
	handler.ServeHTTP(recorder, request)

	if got.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" || got.ParentSpanID != "00f067aa0ba902b7" || got.ProtocolVersion != "v1" {
		t.Fatalf("unexpected trace context: %+v", got)
	}
	if recorder.Header().Get("traceparent") == "" {
		t.Fatal("traceparent response header is missing")
	}
}
