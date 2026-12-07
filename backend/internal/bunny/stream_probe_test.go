package bunny

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/library/1" {
			t.Fatalf("path %s", r.URL.Path)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"Id":1}`))
	}))
	defer srv.Close()
	c := &Client{LibraryID: 1, APIKey: "k", CDNHost: "cdn.example", BaseURL: srv.URL, HTTP: srv.Client()}
	if err := c.Probe(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestProbe404(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"Message":"The requested video library was not found."}`))
	}))
	defer srv.Close()
	c := &Client{LibraryID: 782155, APIKey: "k", CDNHost: "cdn.example", BaseURL: srv.URL, HTTP: srv.Client()}
	if err := c.Probe(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}
