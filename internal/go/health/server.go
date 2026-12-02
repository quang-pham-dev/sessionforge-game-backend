package health

import (
	"context"
	"errors"
	"net/http"
	"time"

	"sessionforge/internal/go/observability"
)

func Handler() http.Handler {
	return HandlerWithMetrics(nil)
}

func HandlerWithMetrics(metrics *observability.Metrics) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("live"))
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	})
	if metrics != nil {
		mux.Handle("GET /metrics", metrics.Handler())
		return metrics.Middleware(mux)
	}
	return mux
}

func Serve(ctx context.Context, address string) error {
	return ServeWithHandler(ctx, address, Handler())
}

func ServeWithMetrics(ctx context.Context, address string, metrics *observability.Metrics) error {
	return ServeWithHandler(ctx, address, HandlerWithMetrics(metrics))
}

func ServeWithHandler(ctx context.Context, address string, handler http.Handler) error {
	server := &http.Server{Addr: address, Handler: handler}
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownContext)
	}()
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
