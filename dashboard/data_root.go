package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// defaultDataRoot is the data root --path defaults to, in path-resolver.mjs's
// getDataRoot() order: CAREER_OPS_ROOT or CAREER_OPS_DATA_DIR, then the
// .career-ops-data marker, then ~/career-ops-data when the code root is a
// plugin install copy, then the code root itself.
func defaultDataRoot() string {
	if envPath := resolveEnvPath(os.Getenv("CAREER_OPS_ROOT")); envPath != "" {
		return envPath
	}
	if envPath := resolveEnvPath(os.Getenv("CAREER_OPS_DATA_DIR")); envPath != "" {
		return envPath
	}
	codeRoot := getRepoRoot()
	if content, err := os.ReadFile(filepath.Join(codeRoot, ".career-ops-data")); err == nil {
		if trimmed := strings.TrimSpace(string(content)); trimmed != "" {
			if filepath.IsAbs(trimmed) {
				return filepath.Clean(trimmed)
			}
			return filepath.Clean(filepath.Join(codeRoot, trimmed))
		}
	}
	// A plugin install copy is replaced on every plugin update, so
	// the code root cannot double as the data root there.
	if home, err := os.UserHomeDir(); err == nil && isPluginInstallCopy(codeRoot, home) {
		return filepath.Join(home, "career-ops-data")
	}
	return codeRoot
}

// isPluginInstallCopy mirrors path-resolver.mjs: dir lies inside cache/,
// marketplaces/ or synced/ under a plugins root
// (CLAUDE_CODE_PLUGIN_CACHE_DIR, and plugins/ under CLAUDE_CONFIG_DIR or
// ~/.claude), compared both as written and with symlinks resolved.
func isPluginInstallCopy(dir, home string) bool {
	var roots []string
	if cacheDir := strings.TrimSpace(os.Getenv("CLAUDE_CODE_PLUGIN_CACHE_DIR")); cacheDir != "" {
		roots = append(roots, cacheDir)
	}
	configDir := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR"))
	if configDir == "" {
		configDir = filepath.Join(home, ".claude")
	}
	roots = append(roots, filepath.Join(configDir, "plugins"))
	for _, root := range roots {
		for _, sub := range []string{"cache", "marketplaces", "synced"} {
			for _, parent := range pathSpellings(filepath.Join(root, sub)) {
				for _, child := range pathSpellings(dir) {
					rel, err := filepath.Rel(parent, child)
					if err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel) {
						return true
					}
				}
			}
		}
	}
	return false
}

// pathSpellings returns the absolute path and its symlink-resolved form; a
// path not on disk yet resolves through its nearest existing ancestor.
func pathSpellings(path string) []string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = filepath.Clean(path)
	}
	out := []string{abs}
	for current, missing := abs, ""; ; {
		if real, err := filepath.EvalSymlinks(current); err == nil {
			out = append(out, filepath.Join(real, missing))
			break
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		missing = filepath.Join(filepath.Base(current), missing)
		current = parent
	}
	if runtime.GOOS == "windows" {
		for i := range out {
			out[i] = strings.ToLower(out[i])
		}
	}
	return out
}
