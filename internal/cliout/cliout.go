// Package cliout gives command-line programs an output writer that keeps its
// first write error. A command prints many lines through the writer and checks
// for a failed write once, before it chooses its exit code, instead of either
// checking every print or silently ignoring failures.
package cliout

import (
	"fmt"
	"io"
)

// Writer wraps an io.Writer and remembers the first error a write returns.
// After a failure it stops writing and returns that error from every later
// Write, so output never resumes partway through.
type Writer struct {
	w   io.Writer
	err error
}

// New returns a Writer that writes to w.
func New(w io.Writer) *Writer {
	return &Writer{w: w}
}

// Write writes p to the underlying writer unless an earlier write failed.
func (w *Writer) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.w.Write(p)
	if err != nil {
		w.err = err
	}
	return n, err
}

// The print methods discard fmt's error because Write has already recorded it
// in w.err; Err reports it.

// Print formats like fmt.Print and writes the result.
func (w *Writer) Print(a ...any) { _, _ = fmt.Fprint(w, a...) }

// Println formats like fmt.Println and writes the result.
func (w *Writer) Println(a ...any) { _, _ = fmt.Fprintln(w, a...) }

// Printf formats like fmt.Printf and writes the result.
func (w *Writer) Printf(format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }

// Err returns the first write error, or nil if every write succeeded.
func (w *Writer) Err() error { return w.err }

// ExitCode returns the exit code a command should use after it returned code.
// A command that reports success (code 0) still fails with 1 when a write to
// stdout or stderr failed, and a failed stdout write is reported on stderr. A
// nonzero code passes through unchanged because the command has already
// reported its own failure.
func ExitCode(code int, stdout, stderr *Writer) int {
	if code != 0 {
		return code
	}
	if err := stdout.Err(); err != nil {
		stderr.Printf("Error: write output: %v\n", err)
		return 1
	}
	if stderr.Err() != nil {
		return 1
	}
	return 0
}
