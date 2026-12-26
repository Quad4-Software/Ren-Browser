//go:build !android && !ios

// SPDX-License-Identifier: MIT

package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPortableRequested(t *testing.T) {
	t.Parallel()

	if portableRequested([]string{"renbrowser"}, "", false) {
		t.Fatal("expected installed mode")
	}
	if !portableRequested([]string{"renbrowser"}, "", true) {
		t.Fatal("expected marker to enable portable mode")
	}
	if !portableRequested([]string{"renbrowser"}, "1", false) {
		t.Fatal("expected env to enable portable mode")
	}
	if !portableRequested([]string{"renbrowser", "--portable"}, "", false) {
		t.Fatal("expected --portable to enable portable mode")
	}
}

func TestMarkerExists(t *testing.T) {
	dir := t.TempDir()
	if markerExists(dir) {
		t.Fatal("marker should be absent")
	}
	if err := os.WriteFile(filepath.Join(dir, portableMarkerName), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !markerExists(dir) {
		t.Fatal("marker should be present")
	}
}

func TestEnablePortableRoot(t *testing.T) {
	oldRoot := dataRoot
	oldPortable := portable
	oldHome := os.Getenv("HOME")
	oldProfile := os.Getenv("USERPROFILE")
	oldAppData := os.Getenv("APPDATA")
	oldLocal := os.Getenv("LOCALAPPDATA")
	t.Cleanup(func() {
		dataRoot = oldRoot
		portable = oldPortable
		_ = os.Setenv("HOME", oldHome)
		_ = os.Setenv("USERPROFILE", oldProfile)
		_ = os.Setenv("APPDATA", oldAppData)
		_ = os.Setenv("LOCALAPPDATA", oldLocal)
	})

	root := t.TempDir()
	if err := enablePortableRoot(root); err != nil {
		t.Fatal(err)
	}
	if !IsPortable() {
		t.Fatal("expected portable mode")
	}
	if DataRoot() != root {
		t.Fatalf("DataRoot() = %q; want %q", DataRoot(), root)
	}
	if got := os.Getenv("USERPROFILE"); got != root {
		t.Fatalf("USERPROFILE = %q; want %q", got, root)
	}
	wantWebView := filepath.Join(root, ".renbrowser", "webview")
	if got := WebViewUserDataPath(); got != wantWebView {
		t.Fatalf("WebViewUserDataPath() = %q; want %q", got, wantWebView)
	}
}
