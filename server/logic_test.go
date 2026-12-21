package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestCapWriter(t *testing.T) {
	w := &capWriter{max: 5}
	n, err := w.Write([]byte("123456789"))
	if err != nil || n != 9 {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if !strings.Contains(w.String(), "truncated") || !strings.HasPrefix(w.String(), "12345") {
		t.Errorf("unexpected capped output %q", w.String())
	}
}

func TestValidateBinary(t *testing.T) {
	if err := validateBinary(""); err == nil {
		t.Error("empty path accepted")
	}
	if err := validateBinary("relative/unic"); err == nil {
		t.Error("relative path accepted")
	}
	if err := validateBinary("/nonexistent/unic"); err == nil {
		t.Error("missing binary accepted")
	}
	if err := validateBinary("/bin/echo"); err != nil {
		t.Errorf("/bin/echo rejected: %v", err)
	}
}

func TestRunUniCWithEcho(t *testing.T) {
	if _, err := os.Stat("/bin/echo"); err != nil {
		t.Skip("no /bin/echo")
	}
	out, err := runUniC("/bin/echo", "run", "fn main() -> int { return 0; }", 5*time.Second)
	if err != nil {
		t.Fatalf("runUniC: %v", err)
	}
	if !strings.Contains(out, "run") || !strings.Contains(out, "main.uni") {
		t.Errorf("unexpected output %q", out)
	}
}

func TestRunUniCRejectsBadModeAndSize(t *testing.T) {
	if _, err := runUniC("/bin/echo", "build", "x", time.Second); err == nil {
		t.Error("bad mode accepted")
	}
	if _, err := runUniC("/bin/echo", "run", strings.Repeat("x", maxSourceBytes+1), time.Second); err == nil {
		t.Error("oversize source accepted")
	}
}
