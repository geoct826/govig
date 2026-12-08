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

// deployEnvs are the only cloud targets for `govig deploy`.
var deployEnvs = []string{"stage", "prod"}

// deployAppYAMLName is the project-root app.yaml govig writes for each deploy
// (injected env_variables). Kept out of git; must live next to source so gcloud
// uses the repo root as the upload root.
const deployAppYAMLName = ".govig-app.yaml"

func deployGCPProject(vars map[string]string, configPath string) (string, error) {
	project := strings.TrimSpace(vars["GCP_PROJECT"])
	if project == "" {
		return "", fmt.Errorf("GCP_PROJECT is empty in %s (set the App Engine project id)", configPath)
	}
	return project, nil
}

// writeDeployAppYAML copies app.yaml with env_variables replaced from config/<env>.env.
func writeDeployAppYAML(root, env string, vars map[string]string) (string, error) {
	_ = env
	base, err := os.ReadFile(filepath.Join(root, "app.yaml"))
	if err != nil {
		return "", err
	}
	injected := make(map[string]string, len(vars)+1)
	for k, v := range vars {
		injected[k] = v
	}
	if _, ok := injected["GAE_APP_ENGINE_APIS"]; !ok {
		injected["GAE_APP_ENGINE_APIS"] = "true"
	}
	var block strings.Builder
	block.WriteString("env_variables:\n")
	for _, k := range sortedKeys(injected) {
		fmt.Fprintf(&block, "  %s: %q\n", k, injected[k])
	}
	replaced, err := replaceEnvVariablesBlock(string(base), block.String())
	if err != nil {
		return "", err
	}
	out := filepath.Join(root, deployAppYAMLName)
	if err := os.WriteFile(out, []byte(replaced), 0o600); err != nil {
		return "", err
	}
	return out, nil
}

func replaceEnvVariablesBlock(appYAML, envBlock string) (string, error) {
	const marker = "env_variables:"
	start := strings.Index(appYAML, marker)
	if start < 0 {
		return "", fmt.Errorf("app.yaml: missing env_variables:")
	}
	rest := appYAML[start+len(marker):]
	nl := strings.IndexByte(rest, '\n')
	if nl < 0 {
		return "", fmt.Errorf("app.yaml: env_variables block truncated")
	}
	i := nl + 1
	for i < len(rest) {
		lineEnd := strings.IndexByte(rest[i:], '\n')
		var line string
		if lineEnd < 0 {
			line = rest[i:]
		} else {
			line = rest[i : i+lineEnd]
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if lineEnd < 0 {
				i = len(rest)
				break
			}
			i += lineEnd + 1
			continue
		}
		break
	}
	var b strings.Builder
	b.WriteString(appYAML[:start])
	b.WriteString(envBlock)
	if !strings.HasSuffix(envBlock, "\n") {
		b.WriteByte('\n')
	}
	b.WriteString(rest[i:])
	return b.String(), nil
}

// writeDeployIgnoreFile copies .gcloudignore and ignores every env/<name>/ except the active deploy env.
func writeDeployIgnoreFile(root, env string) (string, error) {
	basePath := filepath.Join(root, ".gcloudignore")
	base, err := os.ReadFile(basePath)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.Write(base)
	if !strings.HasSuffix(string(base), "\n") {
		b.WriteByte('\n')
	}
	b.WriteString("\n# govig deploy: upload only env/" + env + "/\n")
	for _, name := range deployEnvs {
		if name == env {
			continue
		}
		fmt.Fprintf(&b, "env/%s/\n", name)
	}
	b.WriteString("env/dev/\n")
	out := filepath.Join(os.TempDir(), "govig-"+env+"-gcloudignore")
	if err := os.WriteFile(out, []byte(b.String()), 0o600); err != nil {
		return "", err
	}
	return out, nil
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
		"VITE_GOOGLE_ADS_ID", strings.TrimSpace(vars["GOOGLE_ADS_ID"]),
		"VITE_GOOGLE_ADS_CONVERSIONS", strings.TrimSpace(vars["GOOGLE_ADS_CONVERSIONS"]),
		"VITE_GOOGLE_SITE_VERIFICATION", strings.TrimSpace(vars["GOOGLE_SITE_VERIFICATION"]),
	)
}

// expoAccount maps EXPO_ACCOUNT to the public Expo value. Empty means on.
func expoAccount(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "on":
		return "on", nil
	case "off":
		return "off", nil
	default:
		return "", fmt.Errorf("EXPO_ACCOUNT must be on or off")
	}
}

// expoEnv makes public Expo settings available to the product bundle.
// EXPO_PUBLIC_ACCOUNT does not change Vite admin sign-in.
func expoEnv(vars map[string]string) ([]string, error) {
	account, err := expoAccount(vars["EXPO_ACCOUNT"])
	if err != nil {
		return nil, err
	}
	return withEnv(os.Environ(),
		"EXPO_PUBLIC_GA_MEASUREMENT_ID", strings.TrimSpace(vars["GA_MEASUREMENT_ID"]),
		"EXPO_PUBLIC_ACCOUNT", account,
	), nil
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
