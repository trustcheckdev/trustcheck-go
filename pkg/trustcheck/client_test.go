package trustcheck

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func clientFor(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewWithHTTP(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestCatalog(t *testing.T) {
	c := clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/breaches" || r.URL.Query().Get("q") != "A&B + C" || r.URL.Query().Get("limit") != "10" {
			t.Errorf("unexpected URL %s", r.URL)
		}
		fmt.Fprint(w, `{"totalCatalog":200,"items":[]}`)
	})
	rows, err := c.Breaches(context.Background(), "A&B + C", 10)
	if err != nil || rows.TotalCatalog != 200 {
		t.Fatalf("catalog %+v, error %v", rows, err)
	}
	if _, err = c.Breaches(context.Background(), "", 121); err == nil {
		t.Fatal("invalid limit accepted")
	}
}

func TestHealth(t *testing.T) {
	c := clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"ok":true,"service":"TrustCheck","version":"1","uptimeSeconds":10}`)
	})
	h, err := c.Health(context.Background())
	if err != nil || !h.OK || h.UptimeSeconds != 10 {
		t.Fatalf("health %+v, error %v", h, err)
	}
}

func TestErrors(t *testing.T) {
	c := clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/stats" {
			w.WriteHeader(429)
			return
		}
		fmt.Fprint(w, `{"items":[{}]}`)
	})
	_, err := c.Stats(context.Background())
	var status *HTTPError
	if !errors.As(err, &status) || status.StatusCode != 429 {
		t.Fatalf("wrong status: %v", err)
	}
	if _, err = c.Announcements(context.Background()); err == nil {
		t.Fatal("invalid data accepted")
	}
}
