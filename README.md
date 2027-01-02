# netwhy
[![ci](https://github.com/thegreatkashif/netwhy/actions/workflows/ci.yml/badge.svg)](https://github.com/thegreatkashif/netwhy/actions/workflows/ci.yml)

[![ci](https://github.com/thegreatkashif/netwhy/actions/workflows/ci.yml/badge.svg)](https://github.com/thegreatkashif/netwhy/actions/workflows/ci.yml)


Answers one question: **why is my internet broken?**

Checks IP reachability, system vs direct DNS, captive portals and IPv6,
then tells you the likely cause in plain English. Independent probes run concurrently so a slow or unreachable endpoint does not delay the start of other checks.

## Install

Download a binary for your OS from the Releases page, or:

    go install github.com/thegreatkashif/netwhy@latest

## Usage

    netwhy

## License

MIT

## Options

    netwhy --json       machine-readable output
    netwhy --version    print version

A `?` beside the captive portal check means the probe was inconclusive (for example, it timed out or the test server returned an error). JSON output reports this as `"inconclusive": true`; it is not proof that a captive portal is absent. Other successful connectivity checks may still allow a healthy verdict. The captive portal check tests direct HTTP connectivity and ignores environment HTTP proxies, so a proxy-only connection may make this check inconclusive.

Exit code is `0` when healthy, `1` when a problem is found, and `2` for invalid arguments or report output errors. No positional arguments are accepted. For example:

    netwhy
    case $? in
      1) echo "network problem" ;;
      2) echo "netwhy usage or output error" ;;
    esac
