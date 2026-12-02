package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerExposesUnauthenticatedHealthContract(t *testing.T) {
	for _, path := range []string{"/health/live", "/health/ready"} {
		recorder := httptest.NewRecorder()
		Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", path, recorder.Code, http.StatusOK)
		}
	}
}
