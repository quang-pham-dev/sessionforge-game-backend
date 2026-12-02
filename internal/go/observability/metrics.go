package observability

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

// Metrics is a small provider-neutral HTTP metrics collector. Exporters can
// consume Snapshot without coupling request handlers to a metrics vendor.
type Metrics struct {
	requests              atomic.Int64
	errors                atomic.Int64
	latencyNanos          atomic.Int64
	commandRejections     atomic.Int64
	roomTickDurationNanos atomic.Int64
	queueDepth            atomic.Int64
	reconnects            atomic.Int64
	eventLagMillis        atomic.Int64
	dependencyErrors      atomic.Int64
}

type Snapshot struct {
	Requests          int64 `json:"requests_total"`
	Errors            int64 `json:"errors_total"`
	LatencyNanos      int64 `json:"request_latency_nanos_total"`
	CommandRejections int64 `json:"command_rejections_total"`
	RoomTickNanos     int64 `json:"room_tick_duration_nanos_total"`
	QueueDepth        int64 `json:"queue_depth"`
	Reconnects        int64 `json:"reconnects_total"`
	EventLagMillis    int64 `json:"event_lag_millis"`
	DependencyErrors  int64 `json:"dependency_errors_total"`
}

func NewMetrics() *Metrics { return &Metrics{} }

func (m *Metrics) Snapshot() Snapshot {
	return Snapshot{
		Requests:          m.requests.Load(),
		Errors:            m.errors.Load(),
		LatencyNanos:      m.latencyNanos.Load(),
		CommandRejections: m.commandRejections.Load(),
		RoomTickNanos:     m.roomTickDurationNanos.Load(),
		QueueDepth:        m.queueDepth.Load(),
		Reconnects:        m.reconnects.Load(),
		EventLagMillis:    m.eventLagMillis.Load(),
		DependencyErrors:  m.dependencyErrors.Load(),
	}
}

func (m *Metrics) IncCommandRejections()           { m.commandRejections.Add(1) }
func (m *Metrics) ObserveRoomTick(d time.Duration) { m.roomTickDurationNanos.Add(d.Nanoseconds()) }
func (m *Metrics) SetQueueDepth(depth int64)       { m.queueDepth.Store(depth) }
func (m *Metrics) IncReconnects()                  { m.reconnects.Add(1) }
func (m *Metrics) ObserveEventLag(d time.Duration) { m.eventLagMillis.Store(d.Milliseconds()) }
func (m *Metrics) IncDependencyErrors()            { m.dependencyErrors.Add(1) }

func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(m.Snapshot())
	})
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		wrapped := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(wrapped, r)
		m.requests.Add(1)
		if wrapped.status >= http.StatusBadRequest {
			m.errors.Add(1)
		}
		m.latencyNanos.Add(time.Since(started).Nanoseconds())
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(body)
}
