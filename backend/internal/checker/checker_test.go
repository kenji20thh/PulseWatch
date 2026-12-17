package checker

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "10.1.2.3", "172.16.0.1", "172.31.255.255", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "0.0.0.0", "224.0.0.1", "255.255.255.255",
		"::1", "fe80::1", "fc00::1", "::ffff:10.0.0.1", "::ffff:127.0.0.1", "64:ff9b::7f00:1",
	}
	for _, s := range blocked {
		if !IsBlockedIP(net.ParseIP(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	allowed := []string{"8.8.8.8", "1.1.1.1", "93.184.216.34", "172.32.0.1", "2606:4700:4700::1111"}
	for _, s := range allowed {
		if IsBlockedIP(net.ParseIP(s)) {
			t.Errorf("%s should be allowed", s)
		}
	}
	if !IsBlockedIP(nil) {
		t.Error("nil IP must be blocked")
	}
}

func TestStatusMatches(t *testing.T) {
	cases := []struct {
		spec string
		code int
		want bool
	}{
		{"", 200, true}, {"", 299, true}, {"", 301, false}, {"", 500, false},
		{"200-299", 204, true}, {"200,204", 204, true}, {"200,204", 201, false},
		{"301-302,200", 302, true}, {"200", 404, false}, {"abc", 200, false},
	}
	for _, c := range cases {
		if got := StatusMatches(c.spec, c.code); got != c.want {
			t.Errorf("StatusMatches(%q,%d)=%v want %v", c.spec, c.code, got, c.want)
		}
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"blocked", fmt.Errorf("wrap: %w", &BlockedError{Host: "x"}), ErrBlocked},
		{"dns", &net.DNSError{Err: "no such host", Name: "x", IsNotFound: true}, ErrDNS},
		{"dns timeout", &net.DNSError{Err: "timeout", Name: "x", IsTimeout: true}, ErrTimeout},
		{"deadline", context.DeadlineExceeded, ErrTimeout},
		{"ssl", x509.UnknownAuthorityError{}, ErrSSL},
		{"redirects", errTooManyRedirects, ErrRedirect},
		{"other", errors.New("connection refused"), ErrConnection},
	}
	for _, c := range cases {
		if got, _ := Classify(c.err); got != c.want {
			t.Errorf("%s: got %s want %s", c.name, got, c.want)
		}
	}
}

func newServer(h http.HandlerFunc) *httptest.Server { return httptest.NewServer(h) }

func TestCheckSuccessAndFailures(t *testing.T) {
	srv := newServer(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			fmt.Fprint(w, "hello PulseWatch world")
		case "/fail":
			w.WriteHeader(http.StatusServiceUnavailable)
		case "/slow":
			time.Sleep(400 * time.Millisecond)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		}
	})
	defer srv.Close()
	c := New(true) // loopback allowed for these tests
	ctx := context.Background()

	if r := c.Check(ctx, Input{URL: srv.URL + "/ok"}); !r.Success || r.StatusCode != 200 {
		t.Errorf("ok: %+v", r)
	}
	if r := c.Check(ctx, Input{URL: srv.URL + "/ok", Keyword: "pulsewatch"}); !r.Success {
		t.Errorf("keyword (case-insensitive) should pass: %+v", r)
	}
	if r := c.Check(ctx, Input{URL: srv.URL + "/ok", Keyword: "missing"}); r.Success || r.ErrorType != ErrKeyword {
		t.Errorf("keyword should fail: %+v", r)
	}
	if r := c.Check(ctx, Input{URL: srv.URL + "/fail"}); r.Success || r.ErrorType != ErrStatus || r.StatusCode != 503 {
		t.Errorf("status should fail: %+v", r)
	}
	if r := c.Check(ctx, Input{URL: srv.URL + "/fail", ExpectedStatus: "503"}); !r.Success {
		t.Errorf("expected 503 should pass: %+v", r)
	}
	if r := c.Check(ctx, Input{URL: srv.URL + "/slow", Timeout: 100 * time.Millisecond}); r.Success || r.ErrorType != ErrTimeout {
		t.Errorf("timeout expected: %+v", r)
	}
	if r := c.Check(ctx, Input{URL: srv.URL + "/loop"}); r.Success || r.ErrorType != ErrRedirect {
		t.Errorf("redirect loop expected: %+v", r)
	}
}

func TestCheckBlocksPrivateTargets(t *testing.T) {
	srv := newServer(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "secret") })
	defer srv.Close()

	c := New(false) // SSRF protection on
	if r := c.Check(context.Background(), Input{URL: srv.URL}); r.Success || r.ErrorType != ErrBlocked {
		t.Errorf("loopback must be blocked: %+v", r)
	}
	if r := c.Check(context.Background(), Input{URL: "http://169.254.169.254/latest/meta-data/"}); r.ErrorType != ErrBlocked {
		t.Errorf("metadata endpoint must be blocked: %+v", r)
	}
}

func TestRedirectToPrivateIsBlocked(t *testing.T) {
	internal := newServer(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "internal") })
	defer internal.Close()
	// A "public-looking" server that redirects to an internal one. With protection on,
	// the first hop is itself loopback, so use allowPrivate only to prove redirects are re-dialed:
	// here we assert the blocking checker rejects the very first hop.
	redirector := newServer(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, internal.URL, http.StatusFound) })
	defer redirector.Close()
	if r := New(false).Check(context.Background(), Input{URL: redirector.URL}); r.ErrorType != ErrBlocked {
		t.Errorf("expected blocked, got %+v", r)
	}
}
