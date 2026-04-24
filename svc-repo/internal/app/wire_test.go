package app

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestBuildWiresProductStack(t *testing.T) {
	t.Setenv("DB_PATH", filepath.Join(t.TempDir(), "products.db"))

	a, err := Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if a == nil || a.Router == nil {
		t.Fatal("expected non-nil app and router")
	}

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)
	rec := httptest.NewRecorder()

	a.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}
