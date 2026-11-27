package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLivez(t *testing.T) {
	for method, want := range map[string]int{
		http.MethodGet:  http.StatusOK,
		http.MethodPost: http.StatusMethodNotAllowed,
	} {
		rec := httptest.NewRecorder()
		NewRouter().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, "/livez", nil))
		if rec.Code != want {
			t.Errorf("%s /livez = %d, want %d", method, rec.Code, want)
		}
	}
}
