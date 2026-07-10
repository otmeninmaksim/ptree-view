package proctree

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseStat(t *testing.T) {
	tests := []struct {
		name     string
		stat     string
		wantPID  int
		wantPPID int
		wantName string
		wantErr  bool
	}{
		{"simple", "42 (node) S 1 42 42 0 -1", 42, 1, "node", false},
		{"spaces", "7 (web worker) R 3 7 7 0 -1", 7, 3, "web worker", false},
		{"nested parens", "9 (a(b)) S 4 9 9 0 -1", 9, 4, "a(b)", false},
		{"missing command", "12 S 1", 0, 0, "", true},
		{"bad ppid", "12 (node) S nope", 0, 0, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseStat(tt.stat)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseStat error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got.PID != tt.wantPID || got.PPID != tt.wantPPID || got.Name != tt.wantName {
				t.Fatalf("got %+v, want pid=%d ppid=%d name=%q", got, tt.wantPID, tt.wantPPID, tt.wantName)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	root := t.TempDir()
	writeStat(t, root, "1", "1 (init) S 0 1 1 0 -1")
	writeStat(t, root, "2", "2 (node) S 1 2 2 0 -1")
	writeStat(t, root, "not-a-pid", "3 (skip) S 1 3 3 0 -1")
	procs, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(procs) != 2 {
		t.Fatalf("got %d processes, want 2", len(procs))
	}
	if procs[0].PID != 1 || procs[1].PID != 2 {
		t.Fatalf("unexpected order: %+v", procs)
	}
}

func writeStat(t *testing.T, root, dir, stat string) {
	t.Helper()
	path := filepath.Join(root, dir)
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(filepath.Join(path, "stat"), []byte(stat), 0o644); err != nil {
		t.Fatalf("write stat: %v", err)
	}
}

func TestBuildFilterAndRender(t *testing.T) {
	roots := Build([]Process{
		{PID: 1, PPID: 0, Name: "init"},
		{PID: 2, PPID: 1, Name: "node"},
		{PID: 3, PPID: 2, Name: "node"},
		{PID: 4, PPID: 2, Name: "bash"},
		{PID: 5, PPID: 1, Name: "sshd"},
	})
	if len(roots) != 1 || roots[0].PID != 1 {
		t.Fatalf("unexpected roots: %+v", roots)
	}
	filtered := Filter(roots, Options{Name: "node", MaxDepth: 2})
	var out bytes.Buffer
	if err := Render(&out, filtered); err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	text := out.String()
	for _, want := range []string{"init (1)", "|- node (2)", "|- node (3)"} {
		if !strings.Contains(text, want) {
			t.Fatalf("rendered output missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "bash") {
		t.Fatalf("rendered output should not include bash:\n%s", text)
	}
}
