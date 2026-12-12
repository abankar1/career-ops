package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The dashboard's default --path follows path-resolver.mjs's getDataRoot():
// from a plugin install copy (see isPluginInstallCopy), with no environment override and no
// marker, the data lives in ~/career-ops-data, not next to the code.

// pluginLayout makes a fake home and a checkout under configDir/plugins/sub,
// clears every variable the resolver reads, and runs the test from inside
// the checkout.
func pluginLayout(t *testing.T, sub string) (home, checkout string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{"CAREER_OPS_ROOT", "CAREER_OPS_DATA_DIR", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_PLUGIN_CACHE_DIR"} {
		t.Setenv(name, "")
	}
	checkout = filepath.Join(home, ".claude", "plugins", sub, "career-ops", "1.0.0")
	if err := os.MkdirAll(checkout, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(checkout, "path-resolver.mjs"), []byte("// marker\n"), 0o644); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	chdirForTest(t, checkout)
	return home, checkout
}

func TestDefaultDataRootUsesHomeDataDirForPluginInstallCopy(t *testing.T) {
	for _, sub := range []string{"cache", "marketplaces", "synced"} {
		t.Run(sub, func(t *testing.T) {
			home, _ := pluginLayout(t, sub)
			if got, want := defaultDataRoot(), filepath.Join(home, "career-ops-data"); !sameResolvedDir(got, want) {
				t.Fatalf("defaultDataRoot() = %q, want %q", got, want)
			}
		})
	}
}

func TestDefaultDataRootHonorsConfigDirOverride(t *testing.T) {
	home, checkout := pluginLayout(t, "cache")
	// The checkout is under ~/.claude, but the config dir points elsewhere and
	// the cache dir names the checkout's parent.
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, "elsewhere"))
	if got := defaultDataRoot(); !sameResolvedDir(got, checkout) {
		t.Fatalf("with CLAUDE_CONFIG_DIR elsewhere, defaultDataRoot() = %q, want the checkout %q", got, checkout)
	}
	t.Setenv("CLAUDE_CODE_PLUGIN_CACHE_DIR", filepath.Join(home, ".claude", "plugins"))
	if got, want := defaultDataRoot(), filepath.Join(home, "career-ops-data"); !sameResolvedDir(got, want) {
		t.Fatalf("with CLAUDE_CODE_PLUGIN_CACHE_DIR, defaultDataRoot() = %q, want %q", got, want)
	}
}

func TestDefaultDataRootPrefersEnvAndMarkerOverPluginDefault(t *testing.T) {
	_, checkout := pluginLayout(t, "cache")
	elsewhere := t.TempDir()
	if err := os.WriteFile(filepath.Join(checkout, ".career-ops-data"), []byte(elsewhere+"\n"), 0o644); err != nil {
		t.Fatalf("write marker: %v", err)
	}
	if got := defaultDataRoot(); !sameResolvedDir(got, elsewhere) {
		t.Fatalf("marker: defaultDataRoot() = %q, want %q", got, elsewhere)
	}
	envRoot := t.TempDir()
	t.Setenv("CAREER_OPS_DATA_DIR", envRoot)
	if got := defaultDataRoot(); !sameResolvedDir(got, envRoot) {
		t.Fatalf("env: defaultDataRoot() = %q, want %q", got, envRoot)
	}
}

func TestDefaultDataRootIsCheckoutOutsidePlugins(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{"CAREER_OPS_ROOT", "CAREER_OPS_DATA_DIR", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_PLUGIN_CACHE_DIR"} {
		t.Setenv(name, "")
	}
	// plugins/ itself and a sibling such as plugins/data are not install copies.
	for _, rel := range []string{"checkout", filepath.Join(".claude", "plugins", "data", "career-ops")} {
		root := filepath.Join(home, rel)
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(root, "path-resolver.mjs"), []byte("// marker\n"), 0o644); err != nil {
			t.Fatalf("write marker: %v", err)
		}
		chdirForTest(t, root)
		if got := defaultDataRoot(); !sameResolvedDir(got, root) {
			t.Fatalf("defaultDataRoot() = %q, want the checkout %q", got, root)
		}
	}
}
