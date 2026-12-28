package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/reshap0318/hadirYuk/internal/helpers"
)

const productionProxies = "10.0.0.0/8, 172.16.0.0/12,192.168.0.0/16" // .env.example, with a space

func clientAddr(t *testing.T, proxies, remote, forwarded string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := TrustProxies(r, proxies); err != nil {
		t.Fatal(err)
	}
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, helpers.ClientAddr(c)) })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remote
	if forwarded != "" {
		req.Header.Set("X-Forwarded-For", forwarded)
	}
	req.Header.Set("X-Real-IP", "172.18.0.1") // nginx sees the Docker gateway
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Body.String()
}

// Cloudflare appends the visitor to what the client sent, cloudflared passes it on through the Docker gateway,
// and nginx appends that gateway. The backend sees nginx as the sender.
func TestClientAddr(t *testing.T) {
	const nginx = "172.18.0.3:40000"
	for _, c := range []struct{ name, proxies, remote, forwarded, want string }{
		{"visitor", productionProxies, nginx, "203.0.113.7, 172.18.0.1", "203.0.113.7"},
		{"spoofed public address", productionProxies, nginx, "198.51.100.1, 203.0.113.7, 172.18.0.1", "203.0.113.7"},
		{"spoofed private address", productionProxies, nginx, "10.0.0.1,203.0.113.7, 172.18.0.1", "203.0.113.7"},
		{"garbage", productionProxies, nginx, "x', 203.0.113.7, 172.18.0.1", "203.0.113.7"},
		{"IPv6 visitor", productionProxies, nginx, "2001:db8:1:2:aaaa::1, 172.18.0.1", "2001:db8:1:2::/64"},
		{"opened on the server itself", productionProxies, nginx, "172.18.0.1", "172.18.0.1"},
		{"empty list trusts nobody", "", nginx, "203.0.113.7, 172.18.0.1", "172.18.0.3"},
		{"sender is not a proxy", productionProxies, "203.0.113.9:1", "198.51.100.1", "203.0.113.9"},
	} {
		if got := clientAddr(t, c.proxies, c.remote, c.forwarded); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
	if err := TrustProxies(gin.New(), "172.16.0.0/12,nonsense"); err == nil {
		t.Error("an invalid list must be an error")
	}
}

func TestRateLimitCannotBeSpoofed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := TrustProxies(r, productionProxies); err != nil {
		t.Fatal(err)
	}
	r.Use(RateLimit(helpers.NewRateLimiter(2, 60)))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	get := func(forwarded string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "172.18.0.3:40000"
		req.Header.Set("X-Forwarded-For", forwarded+", 172.18.0.1")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	get("198.51.100.1, 203.0.113.7")
	get("198.51.100.2, 203.0.113.7")
	w := get("198.51.100.3, 203.0.113.7")
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), `"message":"Terlalu banyak permintaan`) {
		t.Errorf("third request: %d %s", w.Code, w.Body)
	}
	if w := get("203.0.113.8"); w.Code != http.StatusOK {
		t.Errorf("another visitor: %d", w.Code)
	}
}
