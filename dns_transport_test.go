package main

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestDirectDNSResolverPreservesTransport(t *testing.T) {
	for _, network := range []string{"udp", "tcp"} {
		t.Run(network, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			sentinel := errors.New("synthetic dial failure")
			calls := 0
			resolver := directDNSResolver(func(gotCtx context.Context, gotNetwork, gotAddr string) (net.Conn, error) {
				calls++
				if gotCtx != ctx {
					t.Error("resolver did not preserve the lookup context")
				}
				if gotNetwork != network {
					t.Errorf("dial transport = %q, want %q", gotNetwork, network)
				}
				if gotAddr != "1.1.1.1:53" {
					t.Errorf("direct DNS address = %q, want 1.1.1.1:53", gotAddr)
				}
				return nil, sentinel
			})
			if !resolver.PreferGo {
				t.Error("direct DNS must use the Go resolver")
			}
			if _, err := resolver.Dial(ctx, network, "192.0.2.1:53"); !errors.Is(err, sentinel) {
				t.Errorf("dial error = %v, want %v", err, sentinel)
			}
			if calls != 1 {
				t.Errorf("dial calls = %d, want 1", calls)
			}
		})
	}
}
