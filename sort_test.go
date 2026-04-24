package main

import (
	"reflect"
	"testing"
)

func TestCompareGoVersion(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"go1.19", "go1.5.3", 1},
		{"go1.5.3", "go1.26.2", -1},
		{"go1.26.2", "go1.26.2-X:nodwarf5", -1},
		{"go1.26.2-X:nodwarf5", "go1.26.2", 1},
		{"go1.26.2-X:nodwarf5", "go1.26.2-Y", -1},
		{"go1.24.5", "go1.25.5 X:nodwarf5", -1},
		{"go1.2beta", "go1.2alpha", 1},
		{"go1.2.alpha", "go1.2.beta", -1},
		{"not-a-version", "go1.26.2", -1},
	}

	for _, tt := range tests {
		got := compareGoVersion(tt.a, tt.b)
		if got != tt.want {
			t.Fatalf("compareGoVersion(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestSortByGoVersion(t *testing.T) {
	results := []*ProcessInfo{
		{GoVersion: "go1.26.2-X:nodwarf5"},
		{GoVersion: "go1.5.3"},
		{GoVersion: "go1.19.50-B:no"},
		{GoVersion: "go1.19.50-A:no"},
		{GoVersion: "go1.19"},
		{GoVersion: "go1.26.2"},
		{GoVersion: "go1.26.20"},
	}

	sortByGoVersion(results)

	var got []string
	for _, r := range results {
		got = append(got, r.GoVersion)
	}
	want := []string{"go1.5.3", "go1.19", "go1.19.50-A:no", "go1.19.50-B:no", "go1.26.2", "go1.26.2-X:nodwarf5", "go1.26.20"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sorted order = %v\nwant %v", got, want)
	}
}
