# netwhy
[![ci](https://github.com/thegreatkashif/netwhy/actions/workflows/ci.yml/badge.svg)](https://github.com/thegreatkashif/netwhy/actions/workflows/ci.yml)

[![ci](https://github.com/thegreatkashif/netwhy/actions/workflows/ci.yml/badge.svg)](https://github.com/thegreatkashif/netwhy/actions/workflows/ci.yml)


Answers one question: **why is my internet broken?**

Checks IP reachability, system vs direct DNS, captive portals and IPv6,
then tells you the likely cause in plain English.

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

Exit code is `0` when healthy and `1` when a problem is found, so it works in scripts:

    netwhy || echo "network problem"
