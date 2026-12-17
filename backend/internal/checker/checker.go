package checker

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Error types stored with each failed check.
const (
	ErrDNS        = "dns"
	ErrTimeout    = "timeout"
	ErrSSL        = "ssl"
	ErrConnection = "connection"
	ErrStatus     = "status"
	ErrKeyword    = "keyword"
	ErrBlocked    = "blocked"
	ErrRedirect   = "redirect"
	ErrRequest    = "request"
)

const (
	maxBodyBytes = 1 << 20 // only the first 1 MB is read for keyword checks
	maxRedirects = 5
)

var errTooManyRedirects = errors.New("too many redirects")

type Input struct {
	URL            string
	Method         string
	Headers        map[string]string
	Body           string
	ExpectedStatus string
	Keyword        string
	Timeout        time.Duration
}

type Result struct {
	Success      bool
	StatusCode   int
	ResponseMs   int // time until response headers arrived (or until failure)
	ErrorType    string
	ErrorMessage string
}

type Checker struct{ client *http.Client }

func New(allowPrivate bool) *Checker {
	transport := &http.Transport{
		Proxy:                  nil, // never honour proxy env vars: they would bypass the SSRF dialer
		DialContext:            safeDialContext(allowPrivate),
		TLSHandshakeTimeout:    10 * time.Second,
		DisableKeepAlives:      true, // every check measures a fresh connection
		MaxResponseHeaderBytes: 64 << 10,
	}
	return &Checker{client: &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errTooManyRedirects
			}
			return nil
		},
	}}
}

func (c *Checker) Check(ctx context.Context, in Input) Result {
	timeout := in.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	method := strings.ToUpper(in.Method)
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	if in.Body != "" && method != http.MethodGet && method != http.MethodHead {
		body = strings.NewReader(in.Body)
	}
	req, err := http.NewRequestWithContext(ctx, method, in.URL, body)
	if err != nil {
		return Result{ErrorType: ErrRequest, ErrorMessage: "invalid request: " + short(err)}
	}
	req.Header.Set("User-Agent", "PulseWatch/1.0")
	for k, v := range in.Headers {
		req.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := c.client.Do(req)
	elapsed := int(time.Since(start).Milliseconds())
	if err != nil {
		t, msg := Classify(err)
		return Result{ResponseMs: elapsed, ErrorType: t, ErrorMessage: msg}
	}
	defer resp.Body.Close()

	res := Result{StatusCode: resp.StatusCode, ResponseMs: elapsed}
	if !StatusMatches(in.ExpectedStatus, resp.StatusCode) {
		res.ErrorType = ErrStatus
		res.ErrorMessage = fmt.Sprintf("unexpected status code %d (expected %s)", resp.StatusCode, orDefault(in.ExpectedStatus, "200-299"))
		return res
	}
	if in.Keyword != "" {
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
		if err != nil {
			res.ErrorType, res.ErrorMessage = Classify(err)
			return res
		}
		if !strings.Contains(strings.ToLower(string(data)), strings.ToLower(in.Keyword)) {
			res.ErrorType = ErrKeyword
			res.ErrorMessage = "keyword not found in response"
			return res
		}
	}
	res.Success = true
	return res
}

// Classify maps a transport error to a stable error type and a readable message.
func Classify(err error) (string, string) {
	var blocked *BlockedError
	if errors.As(err, &blocked) {
		return ErrBlocked, "target resolves to a private or reserved address, which PulseWatch does not monitor"
	}
	var (
		certVerify *tls.CertificateVerificationError
		unknownCA  x509.UnknownAuthorityError
		hostErr    x509.HostnameError
		certErr    x509.CertificateInvalidError
		recordErr  tls.RecordHeaderError
	)
	if errors.As(err, &certVerify) || errors.As(err, &unknownCA) || errors.As(err, &hostErr) ||
		errors.As(err, &certErr) || errors.As(err, &recordErr) {
		return ErrSSL, "SSL/TLS error: " + short(err)
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		if dnsErr.IsTimeout {
			return ErrTimeout, "DNS lookup timed out"
		}
		return ErrDNS, "DNS lookup failed: could not resolve host"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrTimeout, "request timed out"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ErrTimeout, "connection timed out"
	}
	if errors.Is(err, errTooManyRedirects) {
		return ErrRedirect, "too many redirects"
	}
	return ErrConnection, "connection failed: " + short(err)
}

// StatusMatches checks a code against a spec such as "200-299" or "200,204,301-302".
func StatusMatches(spec string, code int) bool {
	for _, part := range strings.Split(orDefault(strings.TrimSpace(spec), "200-299"), ",") {
		lo, hi, ok := parseRange(strings.TrimSpace(part))
		if ok && code >= lo && code <= hi {
			return true
		}
	}
	return false
}

func parseRange(p string) (int, int, bool) {
	a, b, isRange := strings.Cut(p, "-")
	lo, err := strconv.Atoi(strings.TrimSpace(a))
	if err != nil {
		return 0, 0, false
	}
	hi := lo
	if isRange {
		hi, err = strconv.Atoi(strings.TrimSpace(b))
		if err != nil {
			return 0, 0, false
		}
	}
	return lo, hi, hi >= lo
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func short(err error) string {
	s := err.Error()
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}
