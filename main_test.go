package main

import "testing"

func ok(name string) result   { return result{Name: name, OK: true} }
func fail(name string) result { return result{Name: name, OK: false} }

func TestDiagnose(t *testing.T) {
	cases := []struct {
		name                               string
		iface, ip, sys, direct, portal, v6 result
		wantHealthy                        bool
		wantContains                       string
	}{
		{"all good", ok("i"), ok("ip"), ok("s"), ok("d"), ok("p"), ok("v6"), true, "healthy"},
		{"no ipv6 is fine", ok("i"), ok("ip"), ok("s"), ok("d"), ok("p"), fail("v6"), true, "IPv6"},
		{"no interface", fail("i"), fail("ip"), fail("s"), fail("d"), ok("p"), fail("v6"), false, "No active network"},
		{"no internet", ok("i"), fail("ip"), fail("s"), fail("d"), result{Name: "p", Inconclusive: true}, fail("v6"), false, "cannot reach the internet"},
		{"captive portal", ok("i"), ok("ip"), ok("s"), ok("d"), fail("p"), ok("v6"), false, "captive portal"},
		{"broken system dns", ok("i"), ok("ip"), fail("s"), ok("d"), ok("p"), ok("v6"), false, "system DNS resolver"},
		{"dns blocked", ok("i"), ok("ip"), fail("s"), fail("d"), ok("p"), ok("v6"), false, "port 53"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			msg, healthy := diagnose(c.iface, c.ip, c.sys, c.direct, c.portal, c.v6)
			if healthy != c.wantHealthy {
				t.Errorf("healthy = %v, want %v", healthy, c.wantHealthy)
			}
			if !contains(msg, c.wantContains) {
				t.Errorf("verdict %q does not contain %q", msg, c.wantContains)
			}
		})
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
