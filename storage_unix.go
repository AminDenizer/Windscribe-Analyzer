//go:build !windows

package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func windowsStorageBases() (string, string, error) { return "", "", fmt.Errorf("not Windows") }
func platformDocuments(home string) string {
	if runtime.GOOS == "linux" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if b, err := exec.CommandContext(ctx, "xdg-user-dir", "DOCUMENTS").Output(); err == nil {
			if p := strings.TrimSpace(string(b)); filepath.IsAbs(p) {
				return p
			}
		}
	}
	return filepath.Join(home, "Documents")
}
