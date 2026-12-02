package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetricsMiddlewareTracksRequestsAndErrors(t *testing.T) {
	metrics := NewMetrics()
	handler := metrics.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/failure" {
			http.Error(w, "failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	for _, path := range []string{"/ok", "/failure"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	}

	snapshot := metrics.Snapshot()
	if snapshot.Requests != 2 || snapshot.Errors != 1 || snapshot.LatencyNanos <= 0 {
		t.Fatalf("unexpected metrics snapshot: %+v", snapshot)
	}

	recorder := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(recorder.Body.String(), `"requests_total":2`) {
		t.Fatalf("metrics response missing request count: %s", recorder.Body.String())
	}
	metrics.IncCommandRejections()
	metrics.ObserveRoomTick(time.Millisecond)
	metrics.SetQueueDepth(4)
	metrics.IncReconnects()
	metrics.ObserveEventLag(2 * time.Second)
	metrics.IncDependencyErrors()
	if snapshot := metrics.Snapshot(); snapshot.CommandRejections != 1 || snapshot.QueueDepth != 4 || snapshot.Reconnects != 1 || snapshot.EventLagMillis != 2000 || snapshot.DependencyErrors != 1 {
		t.Fatalf("boundary metrics were not recorded: %+v", snapshot)
	}
}
