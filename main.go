package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

// isTerminal reports whether f is connected to a terminal.
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func printJSON(results []*ProcessInfo) error {
	enc := json.NewEncoder(os.Stdout)
	if len(results) == 1 && isTerminal(os.Stdout) {
		enc.SetIndent("", "  ")
	}
	for _, res := range results {
		if err := enc.Encode(res); err != nil {
			return err
		}
	}
	return nil
}

func formatGoEnv(goEnv map[string]string) string {
	pairs := make([]string, 0, len(goEnv))
	for _, key := range goEnvKeys {
		if val, ok := goEnv[key]; ok {
			pairs = append(pairs, key+"="+val)
		}
	}
	return strings.Join(pairs, " ")
}

// packagePath returns the "go install" package path for display.
func packagePath(info *ProcessInfo) string {
	if info.PackagePath != "" {
		return info.PackagePath
	}
	return "?"
}

func printTable(noHeader bool, isPid bool, results []*ProcessInfo) {
	if len(results) == 0 {
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if !noHeader {
		if isPid {
			fmt.Fprintln(w, "PID\tGo Version\tExe\tGo Package\tEnv")
		} else {
			fmt.Fprintln(w, "Go Version\tExe\tGo Package")
		}
	}
	for _, info := range results {
		binaryName := filepath.Base(info.Exe)
		if isPid {
			pid := ""
			if info.PID != 0 {
				pid = fmt.Sprintf("%d", info.PID)
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", pid, info.GoVersion, binaryName, info.PackagePath, formatGoEnv(info.GoEnv))
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s\n", info.GoVersion, binaryName, info.PackagePath)
		}
	}
	_ = w.Flush()
}

func printPackage(results []*ProcessInfo, verbose bool) {
	for _, info := range results {
		if verbose {
			fmt.Printf("%s %s\n", info.Exe, packagePath(info))
		} else {
			fmt.Printf("%s\n", packagePath(info))
		}
	}
}

func pidsAsStrs(pids []int) []string {
	result := make([]string, len(pids))
	for i, v := range pids {
		result[i] = strconv.Itoa(v)
	}
	return result
}

type configFlags struct {
	pid         bool
	json        bool
	sort        bool
	showPackage bool
	noHeader    bool
	debug       bool
	verbose     bool
}

func run(flags configFlags, args []string) error {
	level := slog.LevelInfo
	if flags.debug {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	start := time.Now()
	defer func() {
		slog.Debug("run complete", "elapsed", time.Since(start))
	}()

	inspectPIDs := flags.pid
	scanMode := len(args) == 0
	if scanMode {
		inspectPIDs = true
		pids, err := listGoPIDs()
		if err != nil {
			return err
		}
		args = pidsAsStrs(pids)
		slog.Debug("scan pid enumeration", "elapsed", time.Since(start), "count", len(pids))
	}

	result := make([]*ProcessInfo, 0, len(args))
	var resultErr error
	for _, arg := range args {
		res, err := Inspect(arg, inspectPIDs, flags.verbose)
		if err != nil {
			// Scan mode silently skips inaccessible or non-Go processes.
			// Explicit targets surface the first error at exit.
			if !scanMode && resultErr == nil {
				resultErr = err
			}
			continue
		}
		result = append(result, res)
	}

	if flags.sort {
		sortByGoVersion(result)
	}

	if flags.showPackage {
		printPackage(result, flags.verbose)
		return resultErr
	}

	if flags.json {
		if outErr := printJSON(result); outErr != nil {
			return outErr
		}
		return resultErr
	}

	printTable(flags.noHeader, inspectPIDs, result)
	return resultErr
}

func main() {
	flags := configFlags{}

	root := &cobra.Command{
		Use:   "gover [flags] [pid|binary...]",
		Short: "Inspect Go version info from binaries or running processes",
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return run(flags, args)
		},
	}
	root.Flags().SortFlags = false

	root.Flags().BoolVarP(&flags.pid, "pid", "p", false, "Inspect PIDs rather than binaries")
	root.Flags().BoolVarP(&flags.json, "json", "j", false, "Output JSON")
	root.Flags().BoolVarP(&flags.sort, "sort", "s", false, "Sort output by Go version")
	root.Flags().BoolVar(&flags.showPackage, "package", false, "Output only the package path@version")
	root.Flags().BoolVar(&flags.noHeader, "no-header", false, "Suppress table headers")
	root.Flags().BoolVar(&flags.debug, "debug", false, "Log process scans to stderr")
	root.Flags().BoolVar(&flags.verbose, "verbose", false, "Include build settings in JSON\nInclude binary name with --package")
	root.MarkFlagsMutuallyExclusive("package", "json")

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
