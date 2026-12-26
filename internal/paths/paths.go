// SPDX-License-Identifier: MIT
package paths

import (
	"os"
	"path/filepath"
)

var dataRoot string
var portable bool

func SetDataRoot(root string) {
	dataRoot = root
}

// IsPortable reports whether this process stores data beside the executable.
func IsPortable() bool {
	return portable
}

// WebViewUserDataPath returns the portable WebView2 data directory.
// An empty string means the platform default should be used.
func WebViewUserDataPath() string {
	if !portable {
		return ""
	}
	return filepath.Join(DataRoot(), ".renbrowser", "webview")
}

func DataRoot() string {
	if dataRoot != "" {
		return dataRoot
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return home
}

func Join(elem ...string) string {
	return filepath.Join(append([]string{DataRoot()}, elem...)...)
}
