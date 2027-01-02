package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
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
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, collectReport))
}

// run validates arguments before running probes and reports output failures to
// callers instead of returning a misleading successful health check.
func run(args []string, stdout, stderr io.Writer, collect func() report) int {
	flags := flag.NewFlagSet("netwhy", flag.ContinueOnError)
	flags.SetOutput(stderr)
	jsonOut := flags.Bool("json", false, "print the report as JSON")
	showVersion := flags.Bool("version", false, "print version and exit")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "netwhy: unexpected positional arguments")
		flags.Usage()
		return 2
	}
	if *showVersion {
		if _, err := fmt.Fprintln(stdout, "netwhy", version); err != nil {
			return outputError(stderr, err)
		}
		return 0
	}

	rep := collect()
	var err error
	if *jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		err = enc.Encode(rep)
	} else {
		var output strings.Builder
		fmt.Fprintf(&output, "netwhy %s\n\n", rep.Version)
		for _, r := range rep.Checks {
			mark := "✔"
			if r.Inconclusive {
				mark = "?"
			} else if !r.OK {
				mark = "✘"
			}
			fmt.Fprintf(&output, "%s %-40s %s\n", mark, r.Name, r.Detail)
		}
		fmt.Fprintf(&output, "\nVerdict:\n  %s\n", rep.Verdict)
		_, err = io.WriteString(stdout, output.String())
	}
	if err != nil {
		return outputError(stderr, err)
	}
	if !rep.Healthy {
		return 1
	}
	return 0
}

func outputError(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "netwhy: could not write report: %v\n", err)
	return 2
}

func collectReport() report {
	checks := runProbes(
		ifaceCheck,
		func() result { return tcpCheck("Reach the internet by IP (1.1.1.1)", "tcp4", "1.1.1.1:443") },
		dnsSystem,
		dnsDirect,
		captive,
		func() result { return tcpCheck("IPv6 connectivity", "tcp6", "[2606:4700:4700::1111]:443") },
	)

	verdict, healthy := diagnose(checks[0], checks[1], checks[2], checks[3], checks[4], checks[5])
	return report{
		Version: version,
		Checks:  checks,
		Verdict: verdict,
		Healthy: healthy,
	}
}

// Each diagnostic has its own timeout and does not depend on another probe.
// Run them together while retaining their display and verdict order.
func runProbes(probes ...func() result) []result {
	checks := make([]result, len(probes))
	var wg sync.WaitGroup
	for i, probe := range probes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			checks[i] = probe()
		}()
	}
	wg.Wait()
	return checks
}

func diagnose(iface, ip, sysDNS, directDNS, portal, v6 result) (string, bool) {
	switch {
	case !iface.OK:
		return "No active network connection. Check that Wi-Fi is on or the cable is plugged in.", false
	case !portal.OK && !portal.Inconclusive:
		return "A web request suggests a captive portal is intercepting traffic. Open a browser and log in.", false
	case !ip.OK && !v6.OK:
		if portal.OK {
			return "HTTP connectivity works, but the direct IPv4 and IPv6 TCP probes failed. Check firewall or routing restrictions.", false
		}
		return "You are connected locally but cannot reach the internet. Check your router or ISP.", false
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

func directDNSResolver(dial func(context.Context, string, string) (net.Conn, error)) *net.Resolver {
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			// Preserve TCP fallback when a UDP DNS reply is truncated.
			return dial(ctx, network, "1.1.1.1:53")
		},
	}
}

func dnsDirect() result {
	name := "DNS via 1.1.1.1 directly"
	d := net.Dialer{Timeout: 3 * time.Second}
	r := directDNSResolver(d.DialContext)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := r.LookupHost(ctx, "example.com"); err != nil {
		return result{Name: name, OK: false, Detail: "failed"}
	}
	return result{Name: name, OK: true, Detail: "ok"}
}

func newCaptiveClient() *http.Client {
	// The captive portal check must observe the local network, not a
	// configured HTTP proxy that could return its own redirects or 204.
	// This is a one-shot probe, so do not retain idle connections.
	return &http.Client{
		Transport: &http.Transport{DisableKeepAlives: true},
		Timeout:   4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func captive() result {
	return captiveProbe(newCaptiveClient(), "http://connectivitycheck.gstatic.com/generate_204")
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
