package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	root, err := findRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "govig: %v\n", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "dev":
		err = runDev(root)
	case "build":
		err = runBuildCommand(root, os.Args[2:])
	case "deploy":
		err = runDeploy(root, os.Args[2:])
	case "bootstrap-admin":
		err = runBootstrapAdmin(root, os.Args[2:])
	case "seed-pages":
		err = runSeedPages(root, os.Args[2:])
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "govig: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "govig: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `usage: govig <command>

commands:
  dev               wire features, then start the backend, Vite admin, and Expo product app when present
  build             wire features, then build the Vite app into dist/app (config/prod.env)
  build product <stage|prod>  export Expo web into dist/product/<env>; see docs/deploy.md
  deploy <stage|prod>  build for that env, then deploy to its GCP App Engine project (does not bootstrap an admin); see docs/deploy.md
  bootstrap-admin   create or elevate an admin (--email required; password generated; --password-reset optional). Local: POST into running govigdev. Cloud: --project with ADC.
  seed-pages        insert the seven Home docs when slugs are missing (--overwrite replaces those pages and their blocks). Local: POST into running govigdev. Cloud: --project with ADC.
`)
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		appYAML := filepath.Join(dir, "app.yaml")
		pkg := filepath.Join(dir, "package.json")
		if isFile(appYAML) && isFile(pkg) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("project not found (need app.yaml and package.json)")
		}
		dir = parent
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func generateWire(root string) error {
	cmd := exec.Command("go", "generate", "./feature")
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Println("wiring features")
	return cmd.Run()
}

func featureSchemaNames(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "feature"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		schema := filepath.Join(root, "feature", entry.Name(), "schema.graphql")
		if isFile(schema) {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func sameNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func watchFeatureSchemas(ctx context.Context, root string, known []string, interval time.Duration, generate func(string) error) {
	known = append([]string(nil), known...)
	var failed []string
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			next, err := featureSchemaNames(root)
			if err != nil {
				fmt.Fprintf(os.Stderr, "govig: %v\n", err)
				continue
			}
			if sameNames(known, next) || sameNames(failed, next) {
				continue
			}
			if err := generate(root); err != nil {
				fmt.Fprintf(os.Stderr, "govig: %v\n", err)
				failed = append([]string(nil), next...)
				continue
			}
			failed = nil
			known = next
		}
	}
}

func runBuild(root, env string) error {
	if err := generateWire(root); err != nil {
		return err
	}
	file, err := loadConfigEnv(root, env)
	if err != nil {
		return err
	}
	cmd := exec.Command("npm", "run", "build")
	cmd.Dir = root
	cmd.Env = viteEnv(mergeConfig(file, true))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	fmt.Printf("building Vite app into dist/app (config/%s.env)\n", env)
	return cmd.Run()
}

func runDeploy(root string, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: govig deploy <stage|prod>")
	}
	env := args[0]
	ok := false
	for _, name := range deployEnvs {
		if name == env {
			ok = true
			break
		}
	}
	if !ok {
		return fmt.Errorf("unknown deploy env %q (want stage or prod)", env)
	}
	file, err := loadConfigEnv(root, env)
	if err != nil {
		return err
	}
	vars := mergeConfig(file, false)
	delete(vars, expoAPIKey)
	delete(vars, expoSiteKey)
	project, err := deployGCPProject(vars, configEnvPath(root, env))
	if err != nil {
		return err
	}
	if err := runBuild(root, env); err != nil {
		return err
	}
	if err := ensureDeploySecrets(root, env); err != nil {
		return err
	}
	appYAML, err := writeDeployAppYAML(root, env, vars)
	if err != nil {
		return err
	}
	ignoreFile, err := writeDeployIgnoreFile(root, env)
	if err != nil {
		return err
	}
	if err := deployIndexes(root, project); err != nil {
		return err
	}
	fmt.Printf("deploying to App Engine project %s (config/%s.env + env/%s)\n", project, env, env)
	return runGcloud(root, "app", "deploy", appYAML, "queue.yaml", "cron.yaml",
		"--quiet",
		"--project="+project,
		"--ignore-file="+ignoreFile,
	)
}

func runGcloud(root string, args ...string) error {
	cmd := exec.Command("gcloud", args...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

const devWatchIgnore = `^(?:.*/)?(?:node_modules|apps/mobile)(?:/|$)`

var errDevWatchLimit = errors.New("dev file watch limit reached")

func runDev(root string) error {
	schemas, err := featureSchemaNames(root)
	if err != nil {
		return err
	}
	if err := generateWire(root); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go watchFeatureSchemas(ctx, root, schemas, time.Second, generateWire)

	server, err := devAppserver()
	if err != nil {
		return err
	}
	if err := ensureDevSecrets(root); err != nil {
		return err
	}
	file, err := loadConfigEnv(root, "dev")
	if err != nil {
		return err
	}
	vars := mergeConfig(file, true)
	mobileDir := filepath.Join(root, "apps", "mobile")
	if isFile(filepath.Join(mobileDir, "package.json")) {
		if err := ensureExpoDependencies(ctx, mobileDir); err != nil {
			return err
		}
	} else {
		mobileDir = ""
	}
	if ctx.Err() != nil {
		return nil
	}
	err = runDevStack(ctx, root, server, mobileDir, vars, false)
	if errors.Is(err, errDevWatchLimit) && ctx.Err() == nil {
		fmt.Println("File watch limit reached. Restarting with polling for Go and Vite and Expo Fast Refresh disabled.")
		return runDevStack(ctx, root, server, mobileDir, vars, true)
	}
	return err
}

func runDevStack(ctx context.Context, root, server, mobileDir string, vars map[string]string, lowWatch bool) error {
	// App Engine local file Datastore. Bootstrap posts to this process
	// (/_local/bootstrap-admin); Cloud emulator attach fails on Python 3.14.
	apiArgs := []string{"python3", server, "app.yaml", "--watcher_ignore_re=" + devWatchIgnore}
	viteScript := "dev"
	expoVars, err := expoEnv(vars)
	if err != nil {
		return err
	}
	mobileEnv := withExpoHeap(expoVars)
	var watchLimit chan struct{}
	if lowWatch {
		apiArgs = append(apiArgs, "--use_mtime_file_watcher")
		viteScript = "dev:poll"
		mobileEnv = withEnv(mobileEnv, "CI", "1")
	} else {
		watchLimit = make(chan struct{}, 1)
	}
	type devProcess struct {
		name, dir string
		env, args []string
	}
	processes := []devProcess{
		{"api", root, devPythonEnv(root), append(apiArgs, envVarFlags(vars)...)},
		{"app", root, viteEnv(vars), []string{"npm", "run", viteScript}},
	}
	if mobileDir != "" {
		processes = append(processes, devProcess{"expo", mobileDir, mobileEnv, []string{"npm", "start", "--", "--web", "--port", "8081"}})
	}
	var commands []*exec.Cmd
	for _, process := range processes {
		cmd, err := start(process.name, process.dir, process.env, watchLimit, process.args...)
		if err != nil {
			for _, running := range commands {
				stopTree(running, syscall.SIGKILL)
				_ = running.Wait()
			}
			return err
		}
		commands = append(commands, cmd)
	}

	fmt.Println("API              http://localhost:8080/graphql")
	fmt.Println("Govig admin      http://localhost:5173/govig")
	if mobileDir != "" {
		fmt.Println("Expo product app http://localhost:8081")
	}
	fmt.Println("App Engine admin http://localhost:8000")
	fmt.Println("Bootstrap: govig bootstrap-admin --email=you@example.com")

	return supervise(ctx, watchLimit, commands...)
}

// shortcut: 3072 MB heap, raise when the dev VM has more than ~4 GB free for Expo.
func withExpoHeap(env []string) []string {
	const size = "--max-old-space-size=3072"
	current := ""
	for _, entry := range env {
		if value, ok := strings.CutPrefix(entry, "NODE_OPTIONS="); ok {
			current = value
		}
	}
	if strings.Contains(current, "--max-old-space-size") {
		return env
	}
	value := size
	if strings.TrimSpace(current) != "" {
		value = strings.TrimSpace(current) + " " + size
	}
	return withEnv(env, "NODE_OPTIONS", value)
}

func ensureExpoDependencies(ctx context.Context, dir string) error {
	bin := filepath.Join(dir, "node_modules", ".bin")
	if isFile(filepath.Join(bin, "expo")) && isFile(filepath.Join(bin, "graphql-codegen")) {
		return nil
	}
	fmt.Println("Installing Expo dependencies in apps/mobile")
	install, err := start("expo install", dir, nil, nil, "npm", "ci", "--no-audit", "--no-fund")
	if err != nil {
		return err
	}
	if err := supervise(ctx, nil, install); err != nil {
		return fmt.Errorf("install Expo dependencies: %w", err)
	}
	return nil
}

func ensureDevSecrets(root string) error {
	dir := filepath.Join(root, "env", "dev")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := migrateSecretFile(filepath.Join(root, "env", "private.key"), filepath.Join(dir, "private.key")); err != nil {
		return err
	}
	if err := migrateSecretFile(filepath.Join(root, "env", "public.key"), filepath.Join(dir, "public.key")); err != nil {
		return err
	}
	if err := migrateSecretFile(filepath.Join(root, "secrets", "task_queue_secret"), filepath.Join(dir, "task_queue_secret")); err != nil {
		return err
	}
	if err := migrateSecretFile(filepath.Join(root, "secrets", "bird_api_key"), filepath.Join(dir, "bird_api_key")); err != nil {
		return err
	}
	if err := migrateSecretFile(filepath.Join(dir, "smtp2go_api_key"), filepath.Join(dir, "bird_api_key")); err != nil {
		return err
	}
	if err := ensureSecretFile(filepath.Join(dir, "task_queue_secret"), "govig-dev-task-secret\n"); err != nil {
		return err
	}
	return ensureSecretFile(filepath.Join(dir, "bootstrap_secret"), "govig-dev-bootstrap-secret\n")
}

func ensureSecretFile(path, contents string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.WriteFile(path, []byte(contents), 0o600)
}

func ensureDeploySecrets(root, env string) error {
	dir := filepath.Join(root, "env", env)
	for _, name := range []string{"private.key", "public.key"} {
		path := filepath.Join(dir, name)
		if !isFile(path) {
			return fmt.Errorf("missing %s (create JWT keys under env/%s/)", path, env)
		}
	}
	return nil
}

func migrateSecretFile(oldPath, newPath string) error {
	if _, err := os.Stat(newPath); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	b, err := os.ReadFile(oldPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(filepath.Dir(newPath), 0o700); err != nil {
		return err
	}
	return os.WriteFile(newPath, b, 0o600)
}

func devAppserver() (string, error) {
	if path := os.Getenv("GOVIG_DEV_APPSERVER"); path != "" {
		return path, nil
	}
	if path, err := exec.LookPath("dev_appserver.py"); err == nil {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(home, "google-cloud-sdk", "bin", "dev_appserver.py")
	if isFile(path) {
		return path, nil
	}
	return "", errors.New("dev_appserver.py not found; set GOVIG_DEV_APPSERVER or install the Cloud SDK")
}

func devPythonEnv(root string) []string {
	dir := filepath.Join(root, "dev", "python")
	const key = "PYTHONPATH="
	merged := dir
	env := os.Environ()
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if strings.HasPrefix(entry, key) {
			merged = dir + string(os.PathListSeparator) + entry[len(key):]
			continue
		}
		out = append(out, entry)
	}
	return append(out, key+merged)
}

func start(name, dir string, env []string, watchLimit chan<- struct{}, args ...string) (*exec.Cmd, error) {
	cmd := exec.Command(args[0], args[1:]...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", name, err)
	}
	go prefix(name, stdout, watchLimit)
	go prefix(name, stderr, watchLimit)
	return cmd, nil
}

func prefix(name string, r io.Reader, watchLimit chan<- struct{}) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("[%s] %s\n", name, line)
		if strings.Contains(line, "ENOSPC") && strings.Contains(line, "watch") {
			select {
			case watchLimit <- struct{}{}:
			default:
			}
		}
	}
}

func supervise(ctx context.Context, watchLimit <-chan struct{}, cmds ...*exec.Cmd) error {
	done := make(chan error, len(cmds))
	for _, cmd := range cmds {
		cmd := cmd
		go func() { done <- cmd.Wait() }()
	}

	var first error
	exited := 0
	select {
	case <-ctx.Done():
		fmt.Fprintln(os.Stderr, "\nstopping")
	case <-watchLimit:
		first = errDevWatchLimit
	case err := <-done:
		exited++
		first = err
	}

	for _, cmd := range cmds {
		stopTree(cmd, syscall.SIGINT)
	}

	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for exited < len(cmds) {
		select {
		case <-done:
			exited++
		case <-timeout.C:
			for _, cmd := range cmds {
				stopTree(cmd, syscall.SIGKILL)
			}
			for exited < len(cmds) {
				<-done
				exited++
			}
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	select {
	case <-watchLimit:
		return errDevWatchLimit
	default:
		return first
	}
}

func stopTree(cmd *exec.Cmd, sig syscall.Signal) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, sig)
}
