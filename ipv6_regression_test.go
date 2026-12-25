package main

import (
	"net"
	"testing"
)

func TestIPv6OnlyReachability(t *testing.T) {
	msg, healthy := diagnose(ok("i"), fail("ip"), ok("s"), fail("d"), ok("p"), ok("v6"))
	if !healthy || !contains(msg, "IPv4") {
		t.Fatalf("healthy=%t; verdict=%q; want healthy with IPv4 warning", healthy, msg)
	}
}

func TestUsableInterfaceIP(t *testing.T) {
	for _, c := range []struct {
		ip   string
		want bool
	}{
		{"192.168.1.2", true}, {"2001:db8::1", true}, {"fd00::1", true},
		{"169.254.1.2", false}, {"fe80::1", false}, {"127.0.0.1", false}, {"::1", false}, {"::", false}, {"0.0.0.0", false}, {"ff02::1", false},
	} {
		t.Run(c.ip, func(t *testing.T) {
			if got := usableInterfaceIP(net.ParseIP(c.ip)); got != c.want {
				t.Errorf("usable=%t, want %t", got, c.want)
			}
		})
	}
}
