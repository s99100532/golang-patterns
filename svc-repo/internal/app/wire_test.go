package app

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"svc-repo/internal/shared/db"
)

func TestBuildRouterWiresProductStack(t *testing.T) {
	router, err := BuildRouter(db.Config{
		Path: filepath.Join(t.TempDir(), "products.db"),
	})
	if err != nil {
		t.Fatalf("build router: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}
