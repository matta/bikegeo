package cliout_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/matta/bikegeo/internal/cliout"
)

// failAfter accepts n writes, then fails every write after them.
type failAfter struct {
	n   int
	buf bytes.Buffer
}

var errWrite = errors.New("write failed")

func (f *failAfter) Write(p []byte) (int, error) {
	if f.n == 0 {
		return 0, errWrite
	}
	f.n--
	return f.buf.Write(p)
}

func TestWriterKeepsFirstErrorAndStops(t *testing.T) {
	dst := &failAfter{n: 1}
	w := cliout.New(dst)
	w.Println("first")
	if w.Err() != nil {
		t.Fatalf("Err after a successful write = %v, want nil", w.Err())
	}
	w.Printf("second %d\n", 2)
	if !errors.Is(w.Err(), errWrite) {
		t.Fatalf("Err after a failed write = %v, want %v", w.Err(), errWrite)
	}
	// Allow writes again downstream: the Writer must still refuse them.
	dst.n = 10
	w.Print("third")
	if got := dst.buf.String(); got != "first\n" {
		t.Errorf("underlying output = %q, want only %q", got, "first\n")
	}
	if !errors.Is(w.Err(), errWrite) {
		t.Errorf("Err after a later write = %v, want the first error", w.Err())
	}
}

func TestExitCode(t *testing.T) {
	cases := []struct {
		name       string
		code       int
		stdoutOK   bool
		stderrOK   bool
		want       int
		wantStderr string
	}{
		{"success", 0, true, true, 0, "note\n"},
		{"stdout failed", 0, false, true, 1, "note\nError: write output: write failed\n"},
		{"stderr failed", 0, true, false, 1, ""},
		{"command failed and stdout failed", 2, false, true, 2, "note\n"},
	}
	for _, tc := range cases {
		var stdoutDst, stderrDst failAfter
		if tc.stdoutOK {
			stdoutDst.n = 10
		}
		if tc.stderrOK {
			stderrDst.n = 10
		}
		stdout, stderr := cliout.New(&stdoutDst), cliout.New(&stderrDst)
		stdout.Print("result")
		stderr.Print("note\n")
		if got := cliout.ExitCode(tc.code, stdout, stderr); got != tc.want {
			t.Errorf("%s: ExitCode = %d, want %d", tc.name, got, tc.want)
		}
		if got := stderrDst.buf.String(); got != tc.wantStderr {
			t.Errorf("%s: stderr = %q, want %q", tc.name, got, tc.wantStderr)
		}
	}
}
