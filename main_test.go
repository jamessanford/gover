package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestPrintTableOmitsHeaderWhenRequested(t *testing.T) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	printTable(true, false, []*ProcessInfo{{GoVersion: "go1.22", Exe: "/bin/demo", PackagePath: "example.com/demo@latest"}})

	_ = w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	_ = r.Close()

	out := buf.String()
	if strings.Contains(out, "Go Version") {
		t.Fatalf("unexpected header in output: %q", out)
	}
	if !strings.Contains(out, "go1.22") {
		t.Fatalf("expected table row in output: %q", out)
	}
}
