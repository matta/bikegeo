package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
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

func TestCLIJSONFileMode(t *testing.T) {
	sample := `{
  "name": "triangle_test",
  "points": {
    "a": { "x": 0, "y": 0, "z": 0, "fixed": ["x", "y", "z"] },
    "b": { "x": 300, "y": 0, "z": 0, "fixed": ["y", "z"] },
    "c": { "x": 0, "y": 390, "z": 0, "fixed": ["z"] }
  },
  "measurements": [
    { "id": "m_ab", "type": "dist", "a": "a", "b": "b", "val": 300.0, "sigma": 1.0 },
    { "id": "m_ac", "type": "dist", "a": "a", "b": "c", "val": 400.0, "sigma": 1.0 },
    { "id": "m_bc", "type": "dist", "a": "b", "b": "c", "val": 500.0, "sigma": 1.0 }
  ],
  "outputs": {
    "c_x": { "type": "dx", "a": "a", "b": "c" },
    "c_y": { "type": "dy", "a": "a", "b": "c" }
  }
}`
	tmp := filepath.Join(t.TempDir(), "tri.json")
	if err := os.WriteFile(tmp, []byte(sample), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := run([]string{tmp, "--format", "json"}, &out, &errBuf)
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
}
