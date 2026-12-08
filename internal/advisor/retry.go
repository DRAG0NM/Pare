package advisor

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

type RetryNotice func(attempt, max int, reason string, wait time.Duration)
type AttemptLog struct {
	Attempt      int
	Protocol     string
	RequestBytes int
	RequestID    string
	Duration     time.Duration
	Status       int
	Transient    bool
	Err          string
}

func isTransientError(err error, status int) bool {
	if status == 408 || status == 429 || status == 500 || status == 502 || status == 503 || status == 504 || status >= 520 && status <= 524 {
		return true
	}
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.ErrClosedPipe) || errors.Is(err, net.ErrClosed) {
		return true
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "connection reset") || strings.Contains(s, "connection aborted") || strings.Contains(s, "broken pipe") || strings.Contains(s, "closed pipe") || strings.Contains(s, "closed network connection") || strings.Contains(s, "stream error") || strings.Contains(s, "goaway") || strings.Contains(s, "unexpected eof")
}

func newHTTPClient(headerTimeout time.Duration, insecure bool) *http.Client {
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if insecure {
		tlsConfig.InsecureSkipVerify = true
	}
	return &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext, TLSHandshakeTimeout: 15 * time.Second, ResponseHeaderTimeout: headerTimeout, IdleConnTimeout: 45 * time.Second, MaxIdleConns: 16, MaxIdleConnsPerHost: 4, ExpectContinueTimeout: 2 * time.Second, ForceAttemptHTTP2: true, TLSClientConfig: tlsConfig}}
}

type idleTimeoutReader struct {
	body     io.ReadCloser
	timeout  time.Duration
	timedOut atomic.Bool
}

func (r *idleTimeoutReader) Read(p []byte) (int, error) {
	if r.timeout <= 0 {
		return r.body.Read(p)
	}
	timer := time.AfterFunc(r.timeout, func() {
		r.timedOut.Store(true)
		_ = r.body.Close()
	})
	n, err := r.body.Read(p)
	timer.Stop()
	if err != nil && r.timedOut.Load() {
		return n, context.DeadlineExceeded
	}
	return n, err
}

func newHTTP1Client(headerTimeout time.Duration, insecure bool) *http.Client {
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if insecure {
		tlsConfig.InsecureSkipVerify = true
	}
	t := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: headerTimeout,
		ExpectContinueTimeout: 2 * time.Second,
		DisableKeepAlives:     true,
		TLSClientConfig:       tlsConfig,
		TLSNextProto:          map[string]func(string, *tls.Conn) http.RoundTripper{},
	}
	return &http.Client{Transport: t}
}

func retryWait(attempt int) time.Duration {
	base := time.Second << (attempt - 1)
	return time.Duration(float64(base) * (0.8 + rand.Float64()*0.4))
}

func waitRetry(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
