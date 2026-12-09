// SPDX-License-Identifier: MIT
package rns

import (
	"testing"

	"git.quad4.io/reticulum/Reticulum-Go/pkg/common"

	"renbrowser/internal/nomadnet"
)

func TestClientModeAllowsOnlyNomadnetAnnounces(t *testing.T) {
	cfg := &common.ReticulumConfig{}
	cfg.Filter.AllowedTypes = []string{"custom.type"}
	applyRenBrowserDefaults(cfg)
	applyRenBrowserDefaults(cfg)
	if !cfg.Filter.RequiredOnly || !cfg.Filter.RequiredOnlySet {
		t.Fatal("required_only not enabled")
	}
	want := []string{"custom.type", nomadnet.AspectKey}
	if len(cfg.Filter.AllowedTypes) != len(want) || cfg.Filter.AllowedTypes[0] != want[0] || cfg.Filter.AllowedTypes[1] != want[1] {
		t.Fatalf("allowed types = %v, want %v", cfg.Filter.AllowedTypes, want)
	}
}

func TestTransportModeKeepsAllAnnounces(t *testing.T) {
	cfg := &common.ReticulumConfig{EnableTransport: true}
	applyRenBrowserDefaults(cfg)
	if cfg.Filter.RequiredOnly {
		t.Fatal("required_only must stay off when transport is enabled")
	}
}
