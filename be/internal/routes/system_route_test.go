package routes

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/reshap0318/hadirYuk/internal/helpers"
)

func TestStorageServesSignedPublicFilesOnly(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("QR_SECRET_KEY", "test-secret")
	t.Setenv("APP_URL", "http://app.test")
	for _, f := range []string{"public/avatars/a.png", "public/avatars/b.png", "private/keys/private.pem", "private/logs/x.log"} {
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

	signed := func(path string) string { return strings.TrimPrefix(helpers.GetFileURL(path), "http://app.test") }
	valid := signed("storage/public/avatars/a.png")
	query := valid[strings.Index(valid, "?"):]

	for path, want := range map[string]int{
		valid:                           http.StatusOK,
		"/storage/public/avatars/a.png": http.StatusForbidden,
		"/storage/public/avatars/a.png?expires=9999999999&signature=":                   http.StatusForbidden,
		strings.Replace(valid, "expires=", "expires=9", 1):                              http.StatusForbidden,
		"/storage/public/avatars/b.png" + query:                                         http.StatusForbidden,
		"/storage/public/avatars" + query:                                               http.StatusForbidden,
		"/storage/public/../private/keys/private.pem" + query:                           http.StatusForbidden,
		"/storage/public/%2e%2e/private/keys/private.pem" + query:                       http.StatusForbidden,
		signed("storage/public/avatars/gone.png"):                                       http.StatusNotFound,
		signed("storage/public/avatars"):                                                http.StatusNotFound,
		signed("storage/public/avatars/"):                                               http.StatusForbidden,
		signed("storage/private/keys/private.pem"):                                      http.StatusNotFound,
		"/storage/private/logs/x.log" + query:                                           http.StatusNotFound,
		"/storage/public/../" + signed("storage/private/logs/x.log")[len("/storage/"):]: http.StatusForbidden,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", path, w.Code, want)
		}
		if cc := w.Header().Get("Cache-Control"); strings.HasPrefix(path, "/storage/public/") && !strings.HasPrefix(cc, "private") {
			t.Errorf("%s: Cache-Control %q lets a shared cache keep the file", path, cc)
		}
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodHead, valid, nil))
	if w.Code != http.StatusOK {
		t.Errorf("HEAD: got %d", w.Code)
	}
}

func TestStorageTypeFollowsTheExtension(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("QR_SECRET_KEY", "test-secret")
	t.Setenv("APP_URL", "http://app.test")
	if err := os.MkdirAll("storage/public", 0o755); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterStorageRoutes(r)

	for ext, want := range map[string]string{
		".jpg": "image/jpeg", ".jfif": "image/jpeg", ".png": "image/png", ".gif": "image/gif", ".webp": "image/webp",
		".html": "application/octet-stream", "": "application/octet-stream",
	} {
		name := "storage/public/a" + ext
		if err := os.WriteFile(name, []byte("<!DOCTYPE html><p>x</p>"), 0o600); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, strings.TrimPrefix(helpers.GetFileURL(name), "http://app.test"), nil))
		h := w.Header()
		if w.Code != http.StatusOK || h.Get("Content-Type") != want || h.Get("X-Content-Type-Options") != "nosniff" ||
			h.Get("Content-Security-Policy") != "sandbox; default-src 'none'" {
			t.Errorf("%q: %d %v", ext, w.Code, h)
		}
	}
}
