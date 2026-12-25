package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

var version = "dev"

type result struct {
	Name         string `json:"name"`
	OK           bool   `json:"ok"`
	Detail       string `json:"detail"`
	Inconclusive bool   `json:"inconclusive,omitempty"`
}

type report struct {
	Version string   `json:"version"`
	Checks  []result `json:"checks"`
	Verdict string   `json:"verdict"`
	Healthy bool     `json:"healthy"`
}

func main() {
	jsonOut := flag.Bool("json", false, "print the report as JSON")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("netwhy", version)
		return
	}

	iface := ifaceCheck()
	ip := tcpCheck("Reach the internet by IP (1.1.1.1)", "tcp4", "1.1.1.1:443")
	sysDNS := dnsSystem()
	directDNS := dnsDirect()
	portal := captive()
	v6 := tcpCheck("IPv6 connectivity", "tcp6", "[2606:4700:4700::1111]:443")

	verdict, healthy := diagnose(iface, ip, sysDNS, directDNS, portal, v6)
	rep := report{
		Version: version,
		Checks:  []result{iface, ip, sysDNS, directDNS, portal, v6},
		Verdict: verdict,
		Healthy: healthy,
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(rep)
	} else {
		fmt.Printf("netwhy %s\n\n", version)
		for _, r := range rep.Checks {
			mark := "✔"
			if r.Inconclusive {
				mark = "?"
			} else if !r.OK {
				mark = "✘"
			}
			fmt.Printf("%s %-40s %s\n", mark, r.Name, r.Detail)
		}
		fmt.Printf("\nVerdict:\n  %s\n", verdict)
	}

	if !healthy {
		os.Exit(1)
	}
}

func diagnose(iface, ip, sysDNS, directDNS, portal, v6 result) (string, bool) {
	switch {
	case !iface.OK:
		return "No active network connection. Check that Wi-Fi is on or the cable is plugged in.", false
	case !ip.OK && !v6.OK:
		return "You are connected locally but cannot reach the internet. Check your router or ISP.", false
	case !portal.OK && !portal.Inconclusive:
		return "Internet is reachable but something is intercepting traffic (likely a captive portal). Open a browser and log in.", false
	case !sysDNS.OK && directDNS.OK:
		return "The internet works, but your system DNS resolver is broken. Try another DNS server (e.g. 1.1.1.1).", false
	case !sysDNS.OK && !directDNS.OK:
		return "IP works but DNS fails everywhere. DNS (port 53) may be blocked by your network.", false
	}
	msg := "Everything looks healthy. If a specific site fails, the problem is that site."
	if portal.Inconclusive {
		msg = "Connectivity and system DNS checks passed; the captive portal check was inconclusive."
	}
	if !ip.OK {
		msg += " (IPv4 reachability check failed, but IPv6 works.)"
	}
	if !v6.OK {
		msg += " (No IPv6 here, which is normal on many networks.)"
	}
	return msg, true
}

func ifaceCheck() result {
	name := "Network interface is up"
	ifs, err := net.Interfaces()
	if err != nil {
		return result{Name: name, OK: false, Detail: "could not list interfaces"}
	}
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && usableInterfaceIP(n.IP) {
				return result{Name: name, OK: true, Detail: i.Name}
			}
		}
	}
	return result{Name: name, OK: false, Detail: "no active interface with a usable IPv4 or IPv6 address"}
}

// IsGlobalUnicast also includes private and unique-local addresses, which
// are valid on an active LAN. It excludes loopback, link-local and unspecified IPs.
func usableInterfaceIP(ip net.IP) bool {
	return ip.IsGlobalUnicast()
}

func tcpCheck(name, network, addr string) result {
	d := net.Dialer{Timeout: 3 * time.Second}
	start := time.Now()
	c, err := d.Dial(network, addr)
	if err != nil {
		return result{Name: name, OK: false, Detail: "failed"}
	}
	c.Close()
	return result{Name: name, OK: true, Detail: fmt.Sprintf("%dms", time.Since(start).Milliseconds())}
}

func dnsSystem() result {
	name := "DNS via your system resolver"
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := net.DefaultResolver.LookupHost(ctx, "example.com"); err != nil {
		return result{Name: name, OK: false, Detail: "failed"}
	}
	return result{Name: name, OK: true, Detail: "ok"}
}

func dnsDirect() result {
	name := "DNS via 1.1.1.1 directly"
	r := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(ctx, "udp", "1.1.1.1:53")
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := r.LookupHost(ctx, "example.com"); err != nil {
		return result{Name: name, OK: false, Detail: "failed"}
	}
	return result{Name: name, OK: true, Detail: "ok"}
}

func captive() result {
	client := &http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return captiveProbe(client, "http://connectivitycheck.gstatic.com/generate_204")
}

func captiveProbe(client *http.Client, url string) result {
	name := "No captive portal"
	resp, err := client.Get(url)
	if err != nil {
		return result{Name: name, Detail: "could not test", Inconclusive: true}
	}
	defer resp.Body.Close()
	if resp.StatusCode == 204 {
		return result{Name: name, OK: true, Detail: "ok"}
	}
	detail := fmt.Sprintf("got HTTP %d instead of 204", resp.StatusCode)
	if resp.StatusCode == http.StatusNetworkAuthenticationRequired || (resp.StatusCode >= 200 && resp.StatusCode < 400) {
		return result{Name: name, Detail: detail}
	}
	return result{Name: name, Detail: detail, Inconclusive: true}
}
