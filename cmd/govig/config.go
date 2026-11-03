package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// loadDotEnv reads KEY=VALUE lines. Blank lines and # comments are skipped.
// Values may be wrapped in single or double quotes. Shell-set keys win over the file
// when applyDotEnv is used with overlayShell=true.
func loadDotEnv(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := make(map[string]string)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s: invalid line %q", path, line)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		if key == "" {
			return nil, fmt.Errorf("%s: empty key", path)
		}
		out[key] = val
	}
	return out, sc.Err()
}

func configEnvPath(root, env string) string {
	return filepath.Join(root, "config", env+".env")
}

func loadConfigEnv(root, env string) (map[string]string, error) {
	return loadDotEnv(configEnvPath(root, env))
}

// mergeConfig returns file values, then overlays any key already set in the process environment
// when overlayShell is true (so PUBLIC_BASE_URL in the shell wins for govig dev).
func mergeConfig(file map[string]string, overlayShell bool) map[string]string {
	out := make(map[string]string, len(file))
	for k, v := range file {
		if overlayShell {
			if cur, ok := os.LookupEnv(k); ok {
				out[k] = cur
				continue
			}
		}
		out[k] = v
	}
	return out
}

func writeEnvVarsYAML(path string, vars map[string]string) error {
	var b strings.Builder
	keys := sortedKeys(vars)
	for _, k := range keys {
		fmt.Fprintf(&b, "%s: %q\n", k, vars[k])
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func envVarFlags(vars map[string]string) []string {
	keys := sortedKeys(vars)
	out := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		out = append(out, "--env_var", k+"="+vars[k])
	}
	return out
}

// viteEnv copies the process environment and sets VITE_* keys from config for the Vite app.
func viteEnv(vars map[string]string) []string {
	return withEnv(os.Environ(),
		"VITE_GA_MEASUREMENT_ID", strings.TrimSpace(vars["GA_MEASUREMENT_ID"]),
		"VITE_GOOGLE_ADS_ID", strings.TrimSpace(vars["GOOGLE_ADS_ID"]),
		"VITE_GOOGLE_ADS_CONVERSIONS", strings.TrimSpace(vars["GOOGLE_ADS_CONVERSIONS"]),
		"VITE_GOOGLE_SITE_VERIFICATION", strings.TrimSpace(vars["GOOGLE_SITE_VERIFICATION"]),
	)
}

// withEnv copies base and sets KEY=VALUE pairs, replacing any existing KEY.
func withEnv(base []string, pairs ...string) []string {
	out := append([]string(nil), base...)
	for i := 0; i+1 < len(pairs); i += 2 {
		key, val := pairs[i], pairs[i+1]
		prefix := key + "="
		n := 0
		for _, entry := range out {
			if strings.HasPrefix(entry, prefix) {
				continue
			}
			out[n] = entry
			n++
		}
		out = append(out[:n], prefix+val)
	}
	return out
}
