package main

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	expoAPIKey  = "EXPO_PUBLIC_API_URL"
	expoSiteKey = "EXPO_PUBLIC_SITE_URL"
)

func runBuildCommand(root string, args []string) error {
	if len(args) == 0 {
		return runBuild(root, "prod")
	}
	if len(args) != 2 || args[0] != "product" || !slices.Contains(deployEnvs, args[1]) {
		return fmt.Errorf("usage: govig build [product <stage|prod>]")
	}
	env := args[1]
	config, err := loadConfigEnv(root, env)
	if err != nil {
		return err
	}
	apiURL, err := productAPIURL(config, configEnvPath(root, env))
	if err != nil {
		return err
	}
	siteURL, err := productSiteURL(config[expoSiteKey], configEnvPath(root, env))
	if err != nil {
		return err
	}
	index := "0"
	if env == "prod" {
		index = "1"
	}
	mobile := filepath.Join(root, "apps", "mobile")
	if !isFile(filepath.Join(mobile, "package.json")) {
		return fmt.Errorf("Expo product app not found at %s", mobile)
	}
	if err := ensureExpoDependencies(context.Background(), mobile); err != nil {
		return err
	}

	output := filepath.Join(root, "dist", "product", env)
	expoVars, err := expoEnv(config)
	if err != nil {
		return err
	}
	cmd := exec.Command("npm", "run", "build:web", "--", "--output-dir", output)
	cmd.Dir = mobile
	cmd.Env = append(expoVars, expoAPIKey+"="+apiURL,
		expoSiteKey+"="+siteURL, "GOVIG_WEB_INDEX="+index,
		"GOOGLE_SITE_VERIFICATION="+config["GOOGLE_SITE_VERIFICATION"], "CI=1", "EXPO_NO_DOTENV=1", "EXPO_NO_CLIENT_ENV_VARS=0")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Printf("building Expo web into dist/product/%s (config/%s.env)\n", env, env)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("export Expo web: %w", err)
	}
	return nil
}

func productAPIURL(config map[string]string, configPath string) (string, error) {
	value := strings.TrimSpace(config[expoAPIKey])
	if value == "" {
		return "", fmt.Errorf("%s is empty in %s (set the hosted GraphQL URL)", expoAPIKey, configPath)
	}
	endpoint, err := url.Parse(value)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" ||
		endpoint.User != nil || endpoint.ForceQuery || endpoint.RawQuery != "" ||
		strings.Contains(value, "#") || strings.TrimSuffix(endpoint.EscapedPath(), "/") != "/graphql" {
		return "", fmt.Errorf("%s in %s must be an HTTPS URL ending in /graphql without credentials, a query, or a fragment", expoAPIKey, configPath)
	}
	host := strings.TrimSuffix(strings.ToLower(endpoint.Hostname()), ".")
	ip := net.ParseIP(host)
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || ip.IsLoopback() || ip.IsUnspecified() {
		return "", fmt.Errorf("%s in %s must use a hosted API, not a local address", expoAPIKey, configPath)
	}
	return strings.TrimSuffix(value, "/"), nil
}

func productSiteURL(value, configPath string) (string, error) {
	value = strings.TrimSpace(value)
	origin, err := url.Parse(value)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" ||
		origin.User != nil || origin.ForceQuery || origin.RawQuery != "" ||
		strings.Contains(value, "#") || (origin.EscapedPath() != "" && origin.EscapedPath() != "/") {
		return "", fmt.Errorf("EXPO_PUBLIC_SITE_URL in %s must be an HTTPS origin", configPath)
	}
	return strings.TrimSuffix(value, "/"), nil
}
