package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestCLIBuiltinFenrirModes(t *testing.T) {
	for _, mode := range []string{"fenrir", "fenrir-catalog", "fenrir-free"} {
		t.Run(mode, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := run([]string{mode, "--suggest-next"}, &out, &errBuf)
			if code != 0 {
				t.Fatalf("mode %s exited %d: stderr=%s out=%s", mode, code, errBuf.String(), out.String())
			}
			if !strings.Contains(out.String(), "Status: CONVERGED") {
				t.Errorf("expected CONVERGED in text output, got:\n%s", out.String())
			}
		})
	}
}

func TestCLIJSONOutputAndUnknownTarget(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"fenrir-catalog", "--format", "json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", code, errBuf.String())
	}
	var parsed map[string]any
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, out.String())
	}
	if parsed["status"] != "converged" {
		t.Fatalf("status = %v, want converged", parsed["status"])
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"nope"}, &out, &errBuf); code != 2 {
		t.Fatalf("unknown target exited %d, want 2", code)
	}
}
