package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testRoundTripper func(*http.Request) (*http.Response, error)

func (f testRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCaptiveProbeStatus(t *testing.T) {
	for _, c := range []struct {
		status           int
		ok, inconclusive bool
	}{
		{204, true, false}, {200, false, false}, {302, false, false}, {511, false, false}, {403, false, true}, {503, false, true},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(c.status) }))
		r := captiveProbe(s.Client(), s.URL)
		s.Close()
		if r.OK != c.ok || r.Inconclusive != c.inconclusive {
			t.Errorf("HTTP %d: got %+v", c.status, r)
		}
	}
}
func TestCaptiveProbeUnavailable(t *testing.T) {
	client := &http.Client{Transport: testRoundTripper(func(*http.Request) (*http.Response, error) { return nil, errors.New("unreachable") })}
	r := captiveProbe(client, "http://example.invalid")
	if r.OK || !r.Inconclusive {
		t.Fatalf("got %+v; want inconclusive", r)
	}
	msg, healthy := diagnose(ok("iface"), ok("ip"), ok("s"), ok("d"), r, ok("v6"))
	if !healthy || !contains(msg, "inconclusive") {
		t.Fatalf("healthy=%t verdict=%s", healthy, msg)
	}
}

func TestCaptivePortalWhenDirectInternetBlocked(t *testing.T) {
	for _, status := range []int{http.StatusFound, http.StatusNetworkAuthenticationRequired} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			defer s.Close()
			portal := captiveProbe(s.Client(), s.URL)
			msg, healthy := diagnose(ok("iface"), fail("ipv4"), fail("system"), fail("direct"), portal, fail("ipv6"))
			if healthy || !contains(msg, "captive portal") || contains(msg, "Internet is reachable") {
				t.Fatalf("healthy=%t verdict=%q; want captive portal login advice without claiming internet reachability", healthy, msg)
			}
		})
	}
}

func TestInconclusivePortalDoesNotHideUnreachableInternet(t *testing.T) {
	portal := result{Name: "No captive portal", Inconclusive: true}
	msg, healthy := diagnose(ok("iface"), fail("ipv4"), fail("system"), fail("direct"), portal, fail("ipv6"))
	if healthy || !contains(msg, "cannot reach the internet") {
		t.Fatalf("healthy=%t verdict=%q; want unreachable internet advice", healthy, msg)
	}
}
