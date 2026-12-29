package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pulsewatch/backend/internal/config"
)

// register sends an invalid signup, which is rate limited but never reaches the database.
func register(h http.Handler, peer, forwardedFor string) int {
	req := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader("{}"))
	req.RemoteAddr = peer + ":1234"
	req.Header.Set("X-Forwarded-For", forwardedFor)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code
}

func TestRateLimitClientIP(t *testing.T) {
	for _, tc := range []struct {
		name    string
		proxies []string
		want    int // status for a second visitor after the first used up the limit
	}{
		{"behind a trusted proxy, visitors are counted apart", []string{"10.0.0.1"}, http.StatusBadRequest},
		{"without one, the header is ignored", nil, http.StatusTooManyRequests},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := New(nil, &config.Config{CORSOrigin: "http://localhost:3000", TrustedProxies: tc.proxies})
			for i := 0; i < 5; i++ {
				register(r, "10.0.0.1", "198.51.100.1")
			}
			if got := register(r, "10.0.0.1", "198.51.100.2"); got != tc.want {
				t.Fatalf("status = %d, want %d", got, tc.want)
			}
		})
	}
}
