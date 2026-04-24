package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const integrationBinary = "./gover"

type integrationResult struct {
	PID       int64             `json:"pid,omitempty"`
	Exe       string            `json:"exe"`
	Path      string            `json:"path"`
	Version   string            `json:"version"`
	GoVersion string            `json:"go_version"`
	ExeMTime  int64             `json:"exe_mtime"`
	Package   string            `json:"package,omitempty"`
	GoEnv     map[string]string `json:"go_env,omitempty"`
	Cmdline   string            `json:"cmdline,omitempty"`
	GoBuild   map[string]string `json:"go_build,omitempty"`
}

func runIntegration(t *testing.T, env map[string]string, expectExit int, args ...string) (string, string) {
	t.Helper()

	cmd := exec.Command(integrationBinary, args...)
	if env != nil {
		cmd.Env = os.Environ()
		for k, v := range env {
			cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
		}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if expectExit == 0 {
		require.NoError(t, err, "stderr: %s", strings.TrimSpace(stderr.String()))
	} else {
		require.Error(t, err)
		if exitErr, ok := err.(*exec.ExitError); ok {
			require.Equal(t, expectExit, exitErr.ExitCode(), "stderr: %s", strings.TrimSpace(stderr.String()))
		} else {
			require.FailNow(t, "expected exit error")
		}
	}
	return stdout.String(), stderr.String()
}

func parseJSONLines(t *testing.T, out string) []integrationResult {
	t.Helper()

	lines := strings.Split(out, "\n")
	results := make([]integrationResult, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var res integrationResult
		require.NoError(t, json.Unmarshal([]byte(line), &res))
		results = append(results, res)
	}
	return results
}

func startGoProcess(t *testing.T, extraEnv map[string]string) (*exec.Cmd, int, string) {
	t.Helper()

	dir := t.TempDir()
	src := `package main
import (
  "fmt"
  "os"
  "time"
)
func main() {
  fmt.Println(os.Getpid())
  time.Sleep(60 * time.Second)
}`
	srcPath := filepath.Join(dir, "main.go")
	binPath := filepath.Join(dir, "gotest")
	require.NoError(t, os.WriteFile(srcPath, []byte(src), 0o644))
	build := exec.Command("go", "build", "-o", binPath, srcPath)
	require.NoError(t, build.Run())

	cmd := exec.Command(binPath)
	cmd.Env = os.Environ()
	for k, v := range extraEnv {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())

	buf := make([]byte, 64)
	n, err := stdout.Read(buf)
	require.NoError(t, err)
	pidText := strings.TrimSpace(string(buf[:n]))
	var pid int
	_, err = fmt.Sscanf(pidText, "%d", &pid)
	require.NoError(t, err)
	return cmd, pid, binPath
}

func TestIntegrationBinaryInspection(t *testing.T) {
	stdout, _ := runIntegration(t, nil, 0, "--json", integrationBinary)
	results := parseJSONLines(t, stdout)
	require.Len(t, results, 1)
	assert.Equal(t, "github.com/jamessanford/gover", results[0].Path)
	assert.True(t, strings.HasPrefix(results[0].Version, "v0.0.0"))
	assert.True(t, strings.HasPrefix(results[0].GoVersion, "go"))
	assert.Greater(t, results[0].ExeMTime, int64(0))
	assert.Zero(t, results[0].PID)
	assert.Nil(t, results[0].GoEnv)
}

func TestIntegrationPackageFlag(t *testing.T) {
	stdout, _ := runIntegration(t, nil, 0, "--package", integrationBinary)
	assert.Contains(t, stdout, "github.com/jamessanford/gover@")
}

func TestIntegrationVerboseBinaryJSON(t *testing.T) {
	stdout, _ := runIntegration(t, nil, 0, "--json", "--verbose", integrationBinary)
	results := parseJSONLines(t, stdout)
	require.Len(t, results, 1)
	assert.Contains(t, results[0].GoBuild, "GOARCH")
	assert.NotNil(t, results[0].GoBuild)
	assert.Nil(t, results[0].GoEnv)
	assert.Empty(t, results[0].Cmdline)
}

func TestIntegrationCompactJSONOutput(t *testing.T) {
	stdout, _ := runIntegration(t, nil, 0, "--json", integrationBinary)
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	require.Len(t, lines, 1)
	assert.False(t, strings.HasPrefix(lines[0], "{  "))
	assert.False(t, strings.HasPrefix(lines[0], "{\n"))
}

func TestIntegrationErrorCases(t *testing.T) {
	_, stderr := runIntegration(t, nil, 1, "--json", "/nonexistent/binary")
	assert.True(t, strings.Contains(strings.ToLower(stderr), "no such file") || strings.Contains(strings.ToLower(stderr), "failed"))

	_, stderr = runIntegration(t, nil, 1, "--json", "/bin/ls")
	assert.True(t, strings.Contains(stderr, "not a Go executable") || strings.Contains(stderr, "failed"))

	_, stderr = runIntegration(t, nil, 1, "--json", "--pid", "99999999")
	assert.NotEmpty(t, stderr)

	_, stderr = runIntegration(t, nil, 1, "--json", "--does-not-exist")
	assert.Contains(t, strings.ToLower(stderr), "unknown flag")
	assert.Contains(t, stderr, "Usage:")
}

func TestIntegrationEmptyTableOutput(t *testing.T) {
	stdout, stderr := runIntegration(t, nil, 1, "/bin/ls")
	assert.NotContains(t, stderr, "Usage:")
	assert.Empty(t, strings.TrimSpace(stdout))
}

func TestIntegrationPIDInspection(t *testing.T) {
	proc, pid, _ := startGoProcess(t, nil)
	defer func() {
		_ = proc.Process.Signal(os.Interrupt)
		_ = proc.Wait()
	}()

	stdout, _ := runIntegration(t, nil, 0, "--json", "--pid", fmt.Sprintf("%d", pid))
	results := parseJSONLines(t, stdout)
	require.Len(t, results, 1)
	assert.Equal(t, int64(pid), results[0].PID)
	assert.NotEmpty(t, results[0].Exe)
	assert.Nil(t, results[0].GoEnv)

	stdout, _ = runIntegration(t, nil, 0, "--json", "--verbose", "--pid", fmt.Sprintf("%d", pid))
	results = parseJSONLines(t, stdout)
	require.Len(t, results, 1)
	assert.NotEmpty(t, results[0].Cmdline)
	assert.NotNil(t, results[0].GoBuild)
	assert.Nil(t, results[0].GoEnv)
}

func TestIntegrationPIDGoRuntimeEnvVars(t *testing.T) {
	proc, pid, _ := startGoProcess(t, map[string]string{
		"GOMAXPROCS": "3",
		"GOGC":       "150",
		"GODEBUG":    "gctrace=1",
		"HOME":       "/tmp",
	})
	defer func() {
		_ = proc.Process.Signal(os.Interrupt)
		_ = proc.Wait()
	}()

	stdout, _ := runIntegration(t, nil, 0, "--json", "--verbose", "--pid", fmt.Sprintf("%d", pid))
	results := parseJSONLines(t, stdout)
	require.Len(t, results, 1)
	ge := results[0].GoEnv
	assert.Equal(t, "3", ge["GOMAXPROCS"])
	assert.Equal(t, "150", ge["GOGC"])
	assert.Equal(t, "gctrace=1", ge["GODEBUG"])
	assert.NotContains(t, ge, "HOME")
	assert.NotContains(t, ge, "GORACE")
}

func TestMain(m *testing.M) {
	if _, err := os.Stat(integrationBinary); err != nil {
		fmt.Fprintln(os.Stderr, "skipping integration tests; build ./gover first")
		os.Exit(0)
	}
	if runtime.GOOS == "windows" {
		fmt.Fprintln(os.Stderr, "integration tests require POSIX process behavior")
		os.Exit(1)
	}
	os.Exit(m.Run())
}
