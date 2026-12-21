package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxSourceBytes = 16 * 1024
	maxOutputBytes = 8 * 1024
)

// capWriter keeps at most max bytes and notes truncation.
type capWriter struct {
	buf       strings.Builder
	max       int
	truncated bool
}

func (w *capWriter) Write(p []byte) (int, error) {
	room := w.max - w.buf.Len()
	if room > 0 {
		if len(p) > room {
			w.buf.Write(p[:room])
			w.truncated = true
		} else {
			w.buf.Write(p)
		}
	} else {
		w.truncated = true
	}
	return len(p), nil // always consume so the child never blocks on a full pipe
}

func (w *capWriter) String() string {
	if w.truncated {
		return w.buf.String() + "\n… (output truncated)"
	}
	return w.buf.String()
}

// validateBinary checks the admin-configured path without executing it.
func validateBinary(path string) error {
	if path == "" {
		return fmt.Errorf("unic binary path is not configured by an admin")
	}
	if !filepath.IsAbs(path) {
		return fmt.Errorf("unic binary path must be absolute")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("unic binary not found at configured path")
	}
	if info.IsDir() || info.Mode()&0o111 == 0 {
		return fmt.Errorf("configured path is not an executable file")
	}
	return nil
}

// runUniC writes source to a temp dir and runs `unic <mode> main.uni`
// (mode is "run" or "check", matching the UniC CLI). No shell is involved.
func runUniC(binary, mode, source string, timeout time.Duration) (string, error) {
	if mode != "run" && mode != "check" {
		return "", fmt.Errorf("unsupported mode %q", mode)
	}
	if len(source) > maxSourceBytes {
		return "", fmt.Errorf("source too large (16 KiB cap)")
	}
	if err := validateBinary(binary); err != nil {
		return "", err
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	if timeout > 30*time.Second {
		timeout = 30 * time.Second
	}
	dir, err := os.MkdirTemp("", "unic-plugin-*")
	if err != nil {
		return "", fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "main.uni")
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		return "", fmt.Errorf("write source: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, mode, file)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + dir}
	out := &capWriter{max: maxOutputBytes}
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.Stdin = strings.NewReader("")
	runErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return out.String(), fmt.Errorf("timed out after %s", timeout)
	}
	if runErr != nil {
		return out.String(), fmt.Errorf("unic exited with error: %v", runErr)
	}
	return out.String(), nil
}
