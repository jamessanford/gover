package main

import (
	"debug/buildinfo"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

// ProcessInfo represents the inspection result for a Go process or binary.
// Core fields are always populated; verbose fields use omitempty.
type ProcessInfo struct {
	PID       int64  `json:"pid,omitempty"`
	Exe       string `json:"exe"`
	Path      string `json:"path"`
	Version   string `json:"version"`
	GoVersion string `json:"go_version"`
	ExeMTime  int64  `json:"exe_mtime"`

	// Populated unconditionally but only included in output when non-empty.
	PackagePath string `json:"package,omitempty"`

	// Populated for running PIDs.
	GoEnv   map[string]string `json:"go_env,omitempty"`
	Cmdline string            `json:"cmdline,omitempty"`

	// Verbose-only fields (omitted unless --verbose).
	GoBuild map[string]string `json:"go_build,omitempty"`
}

// readBuildInfo reads Go build information from a binary path or PID string.
// For PID targets, it opens /proc/<pid>/exe on Linux and the platform-specific
// executable path elsewhere. Returns the BuildInfo and the resolved executable
// path.
func readBuildInfo(target string, isPid bool) (*buildinfo.BuildInfo, string, error) {
	path := target
	if isPid {
		pid, err := strconv.ParseInt(target, 10, 64)
		if err != nil {
			return nil, "", fmt.Errorf("expected PID, not %q", target)
		}
		path, err = procExePath(int(pid))
		if err != nil {
			return nil, "", err
		}
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()

	bi, err := buildinfo.Read(f)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", path, err)
	}

	if isPid {
		path = resolveExePath(path)
	}
	return bi, path, nil
}

// resolveVersion returns the module version suitable for display, substituting
// fallback when the buildinfo version is missing or a pseudo-"(devel)" marker.
func resolveVersion(version, fallback string) string {
	if version == "" || version == "(devel)" {
		return fallback
	}
	return version
}

// Inspect reads build information for a Go binary or process and returns a
// populated ProcessInfo. When isPid is true, target must be a numeric PID
// string. When verbose is true, build settings and cmdline are included.
func Inspect(target string, isPid bool, verbose bool) (*ProcessInfo, error) {
	start := time.Now()
	bi, exe, err := readBuildInfo(target, isPid)
	if err != nil {
		return nil, err
	}

	info := &ProcessInfo{
		Exe:       exe,
		Path:      bi.Path,
		Version:   resolveVersion(bi.Main.Version, "devel"),
		GoVersion: bi.GoVersion,
	}

	var pid int64
	if isPid {
		pid, err = strconv.ParseInt(target, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("expected PID, not %q", target)
		}
		info.PID = pid
	}

	if stat, err := os.Stat(exe); err == nil {
		info.ExeMTime = stat.ModTime().Unix()
	}

	if bi.Path != "" {
		info.PackagePath = bi.Path + "@" + resolveVersion(bi.Main.Version, "latest")
	}

	if isPid {
		info.GoEnv = readGoEnv(int(pid))
		info.Cmdline = readCmdline(int(pid))
	}

	if verbose {
		info.GoBuild = make(map[string]string, len(bi.Settings))
		for _, s := range bi.Settings {
			info.GoBuild[s.Key] = s.Value
		}
	}

	slog.Debug("inspect complete", "target", target, "is_pid", isPid, "elapsed", time.Since(start))
	return info, nil
}
