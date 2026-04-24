//go:build !linux

package main

import (
	"log/slog"
	"sort"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

func procExePath(pid int) (string, error) {
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return "", err
	}
	return p.Exe()
}

func resolveExePath(procPath string) string { return procPath }

func readGoEnv(pid int) map[string]string {
	start := time.Now()
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return nil
	}
	envs, err := p.Environ()
	if err != nil {
		slog.Debug("readGoEnv", "pid", pid, "elapsed", time.Since(start), "error", err)
		return nil
	}
	slog.Debug("readGoEnv", "pid", pid, "elapsed", time.Since(start), "count", len(envs))
	return filterGoEnv(envs)
}

func readCmdline(pid int) string {
	start := time.Now()
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return ""
	}
	cmdline, err := p.Cmdline()
	if err != nil {
		slog.Debug("readCmdline", "pid", pid, "elapsed", time.Since(start), "error", err)
		return ""
	}
	slog.Debug("readCmdline", "pid", pid, "elapsed", time.Since(start), "len", len(cmdline))
	return cmdline
}

func listGoPIDs() ([]int, error) {
	start := time.Now()
	procs, err := process.Processes()
	if err != nil {
		return nil, err
	}
	pids := make([]int, 0, len(procs))
	for _, p := range procs {
		pid := int(p.Pid)
		slog.Debug("scanning process", "pid", pid)
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	slog.Debug("listGoPIDs", "elapsed", time.Since(start), "count", len(pids))
	return pids, nil
}
