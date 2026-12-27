package routes

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStorageServesPublicOnly(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, f := range []string{"public/avatars/a.png", "private/keys/private.pem", "private/logs/x.log"} {
		p := filepath.Join("storage", f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterStorageRoutes(r)
	for path, want := range map[string]int{
		"/storage/public/avatars/a.png":               http.StatusOK,
		"/storage/private/keys/private.pem":           http.StatusNotFound,
		"/storage/private/logs/x.log":                 http.StatusNotFound,
		"/storage/public/../private/keys/private.pem": http.StatusNotFound,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", path, w.Code, want)
		}
	}
}
