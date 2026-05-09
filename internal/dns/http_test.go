package dns

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestHTTPHandlers(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(filepath.Join(dir, "resolv.conf"))
	srv := NewHTTPServer(m, log.New(io.Discard, "", 0))
	h := srv.Handler()

	t.Run("add and list", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/dns", bytes.NewBufferString(`{"server":"8.8.8.8"}`))
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("want 201 got %d", rec.Code)
		}

		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, "/dns", nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("want 200 got %d", rec.Code)
		}
	})

	t.Run("invalid payload", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/dns", bytes.NewBufferString(`{`))
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("want 400 got %d", rec.Code)
		}
	})
}
