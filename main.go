package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

var version = "dev"

type result struct {
	name   string
	ok     bool
	detail string
}

func main() {
	fmt.Printf("netwhy %s\n\n", version)

	ip := tcpCheck("Reach the internet by IP (1.1.1.1)", "tcp4", "1.1.1.1:443")
	sysDNS := dnsSystem()
	directDNS := dnsDirect()
	portal := captive()
	v6 := tcpCheck("IPv6 connectivity", "tcp6", "[2606:4700:4700::1111]:443")

	for _, r := range []result{ip, sysDNS, directDNS, portal, v6} {
		mark := "✔"
		if !r.ok {
			mark = "✘"
		}
		fmt.Printf("%s %-40s %s\n", mark, r.name, r.detail)
	}

	fmt.Println("\nVerdict:")
	switch {
	case !ip.ok:
		fmt.Println("  You have no working internet path. Check Wi-Fi/cable, router, or your ISP.")
	case !portal.ok && portal.detail != "":
		fmt.Println("  Internet is reachable but something is intercepting traffic (likely a captive portal). Open a browser and log in.")
	case !sysDNS.ok && directDNS.ok:
		fmt.Println("  The internet works, but your system DNS resolver is broken. Try another DNS server (e.g. 1.1.1.1).")
	case !sysDNS.ok && !directDNS.ok:
		fmt.Println("  IP works but DNS fails everywhere. DNS (port 53) may be blocked by your network.")
	default:
		fmt.Println("  Everything looks healthy. If a specific site fails, the problem is that site.")
		if !v6.ok {
			fmt.Println("  (No IPv6 here, which is normal on many networks.)")
		}
	}
}

func tcpCheck(name, network, addr string) result {
	d := net.Dialer{Timeout: 3 * time.Second}
	start := time.Now()
	c, err := d.Dial(network, addr)
	if err != nil {
		return result{name, false, "failed"}
	}
	c.Close()
	return result{name, true, fmt.Sprintf("%dms", time.Since(start).Milliseconds())}
}

func dnsSystem() result {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := net.DefaultResolver.LookupHost(ctx, "example.com")
	if err != nil {
		return result{"DNS via your system resolver", false, "failed"}
	}
	return result{"DNS via your system resolver", true, "ok"}
}

func dnsDirect() result {
	r := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(ctx, "udp", "1.1.1.1:53")
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := r.LookupHost(ctx, "example.com")
	if err != nil {
		return result{"DNS via 1.1.1.1 directly", false, "failed"}
	}
	return result{"DNS via 1.1.1.1 directly", true, "ok"}
}

func captive() result {
	name := "No captive portal"
	client := &http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Get("http://connectivitycheck.gstatic.com/generate_204")
	if err != nil {
		return result{name, true, "(could not test)"}
	}
	defer resp.Body.Close()
	if resp.StatusCode == 204 {
		return result{name, true, "ok"}
	}
	return result{name, false, fmt.Sprintf("got HTTP %d instead of 204", resp.StatusCode)}
}
