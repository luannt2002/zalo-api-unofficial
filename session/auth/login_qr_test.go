package auth

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/luannt2002/zalo-api-unofficial/session"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestWaitingScan_RebuildsFormBodyOnPollRetry(t *testing.T) {
	var attempts int
	var bodies []string

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			attempts++
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatalf("read body attempt %d: %v", attempts, err)
			}
			bodies = append(bodies, string(raw))

			var payload string
			if attempts == 1 {
				payload = `{"error_code":8,"error_message":"keep waiting"}`
			} else {
				payload = `{"error_code":0,"error_message":"ok","data":{"avatar":"a","display_name":"Test"}}`
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(payload)),
			}, nil
		}),
	}

	sc := session.NewContext(session.WithHTTPClient(client))
	sc.SetUserAgent("test-agent")
	res, err := waitingScan(context.Background(), sc, "2606161423", "qr-code-123")
	if err != nil {
		t.Fatalf("waitingScan failed: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("expected 2 poll attempts, got %d", attempts)
	}
	if res.Data.DisplayName != "Test" {
		t.Fatalf("expected display_name=Test, got %q", res.Data.DisplayName)
	}
	for i, b := range bodies {
		if !strings.Contains(b, "code=qr-code-123") || !strings.Contains(b, "v=2606161423") {
			t.Fatalf("attempt %d sent missing/empty form body: %q", i+1, b)
		}
	}
}

func TestWaitingConfirm_RebuildsFormBodyOnPollRetry(t *testing.T) {
	var attempts int
	var bodies []string

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			attempts++
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatalf("read body attempt %d: %v", attempts, err)
			}
			bodies = append(bodies, string(raw))

			var payload string
			if attempts == 1 {
				payload = `{"error_code":8,"error_message":"keep waiting"}`
			} else {
				payload = `{"error_code":0,"error_message":"ok","data":{}}`
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(payload)),
			}, nil
		}),
	}

	sc := session.NewContext(session.WithHTTPClient(client))
	sc.SetUserAgent("test-agent")
	_, err := waitingConfirm(context.Background(), sc, "2606161423", "qr-code-456")
	if err != nil {
		t.Fatalf("waitingConfirm failed: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("expected 2 poll attempts, got %d", attempts)
	}
	for i, b := range bodies {
		if !strings.Contains(b, "code=qr-code-456") || !strings.Contains(b, "gAction=CONFIRM_QR") {
			t.Fatalf("attempt %d sent missing/empty form body: %q", i+1, b)
		}
	}
}
