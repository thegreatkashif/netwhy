package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCaptiveClientBypassesEnvironmentProxy(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://192.0.2.1:8080")
	client := newCaptiveClient()
	transport, ok := client.Transport.(*http.Transport)
	if !ok || transport.Proxy != nil {
		t.Fatal("captive portal probe must use direct HTTP, not an environment proxy")
	}
}

func TestCaptiveClientDoesNotFollowLoginRedirect(t *testing.T) {
	requests := make(chan string, 2)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		if r.URL.Path == "/login" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Redirect(w, r, "/login", http.StatusFound)
	}))
	defer s.Close()
	got := captiveProbe(newCaptiveClient(), s.URL)
	if got.OK || got.Inconclusive || !contains(got.Detail, "302") {
		t.Fatalf("redirect should be reported as a possible captive portal: %+v", got)
	}
	if len(requests) != 1 {
		t.Fatalf("probe followed login redirect: %d requests", len(requests))
	}
}
