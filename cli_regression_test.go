package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("synthetic output failure")
}

func TestRunRejectsInvalidArgumentsWithoutProbes(t *testing.T) {
	for _, args := range [][]string{{"unexpected"}, {"--version", "unexpected"}, {"--unknown"}, {"--json", "--", "unexpected"}} {
		var out, errOut bytes.Buffer
		collect := func() report {
			t.Fatal("invalid arguments must not trigger probes")
			return report{}
		}
		if code := run(args, &out, &errOut, collect); code != 2 || out.Len() != 0 || errOut.Len() == 0 {
			t.Errorf("args=%v: code=%d stdout=%q stderr=%q", args, code, out.String(), errOut.String())
		}
	}
}

func TestRunVersionAndHelpWithoutProbes(t *testing.T) {
	collect := func() report {
		t.Fatal("version/help must not trigger probes")
		return report{}
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--version"}, &out, &errOut, collect); code != 0 || out.String() != "netwhy "+version+"\n" {
		t.Fatalf("code=%d stdout=%q", code, out.String())
	}
	if code := run([]string{"--help"}, &out, &errOut, collect); code != 0 || !strings.Contains(errOut.String(), "Usage of netwhy") {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
}

func TestRunSyntheticReport(t *testing.T) {
	for _, healthy := range []bool{true, false} {
		for _, jsonMode := range []bool{true, false} {
			rep := report{
				Version: "fixture",
				Checks: []result{
					{Name: "Interface", OK: true},
					{Name: "Unavailable", Inconclusive: true},
					{Name: "Probe failed"},
				},
				Verdict: "synthetic verdict",
				Healthy: healthy,
			}
			args := []string{}
			if jsonMode {
				args = append(args, "--json")
			}
			wantCode := 0
			if !healthy {
				wantCode = 1
			}
			var out, errOut bytes.Buffer
			calls := 0
			code := run(args, &out, &errOut, func() report { calls++; return rep })
			if code != wantCode || calls != 1 || errOut.Len() != 0 {
				t.Fatalf("healthy=%t json=%t code=%d calls=%d stderr=%q", healthy, jsonMode, code, calls, errOut.String())
			}
			if jsonMode {
				var got report
				if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Healthy != healthy || got.Verdict != rep.Verdict || len(got.Checks) != 3 || !got.Checks[1].Inconclusive {
					t.Fatalf("unexpected JSON report: %q err=%v", out.String(), err)
				}
			} else {
				for _, marker := range []string{"netwhy fixture", "✔ Interface", "? Unavailable", "✘ Probe failed", rep.Verdict} {
					if !strings.Contains(out.String(), marker) {
						t.Errorf("text missing %q: %q", marker, out.String())
					}
				}
			}
		}
	}
}

func TestRunReportsOutputFailure(t *testing.T) {
	for _, args := range [][]string{{}, {"--json"}, {"--version"}} {
		for _, healthy := range []bool{true, false} {
			var errOut bytes.Buffer
			code := run(args, failingWriter{}, &errOut, func() report { return report{Healthy: healthy} })
			if code != 2 || !strings.Contains(errOut.String(), "synthetic output failure") {
				t.Errorf("args=%v healthy=%t code=%d stderr=%q", args, healthy, code, errOut.String())
			}
		}
	}
	if code := run([]string{"--version"}, io.Discard, io.Discard, func() report { return report{} }); code != 0 {
		t.Errorf("successful output should return 0, got %d", code)
	}
}
