//go:build !android && !ios

// SPDX-License-Identifier: MIT

package paths

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const portableMarkerName = "portable"

func init() {
	applyPortable()
}

func applyPortable() {
	if dataRoot != "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	root := filepath.Dir(exe)
	if !portableRequested(os.Args, os.Getenv("REN_BROWSER_PORTABLE"), markerExists(root)) {
		return
	}
	if err := enablePortableRoot(root); err != nil {
		log.Fatalf("portable mode: %v", err)
	}
}

func portableRequested(args []string, env string, marker bool) bool {
	if marker {
		return true
	}
	if envTruthy(env) {
		return true
	}
	for _, arg := range args {
		if arg == "--portable" || arg == "-portable" {
			return true
		}
	}
	return false
}

func markerExists(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, portableMarkerName))
	return err == nil && !info.IsDir()
}

func envTruthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func enablePortableRoot(root string) error {
	if root == "" {
		return fmt.Errorf("empty portable root")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return err
	}
	probe := filepath.Join(root, ".renbrowser")
	if err := os.MkdirAll(probe, 0o700); err != nil {
		return fmt.Errorf("portable directory is not writable: %w", err)
	}
	for _, key := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
		if err := os.Setenv(key, root); err != nil {
			return err
		}
	}
	SetDataRoot(root)
	portable = true
	return nil
}
