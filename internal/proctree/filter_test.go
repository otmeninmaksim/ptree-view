package proctree

import (
	"strings"
	"testing"
)

func TestFilterDepthAndName(t *testing.T) {
	roots := Build([]Process{
		{PID: 1, PPID: 0, Name: "init"},
		{PID: 2, PPID: 1, Name: "node"},
		{PID: 3, PPID: 2, Name: "node"},
		{PID: 4, PPID: 2, Name: "bash"},
		{PID: 5, PPID: 1, Name: "sshd"},
	})
	tests := []struct {
		name      string
		opts      Options
		wantNames []string
	}{
		{"all", Options{}, []string{"init", "node", "node", "bash", "sshd"}},
		{"depth two", Options{MaxDepth: 2}, []string{"init", "node", "node", "bash", "sshd"}},
		{"depth one", Options{MaxDepth: 1}, []string{"init", "node", "sshd"}},
		{"name match", Options{Name: "NODE"}, []string{"init", "node", "node"}},
		{"no match", Options{Name: "postgres"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flattenNames(Filter(roots, tt.opts))
			if strings.Join(got, "/") != strings.Join(tt.wantNames, "/") {
				t.Fatalf("got %v, want %v", got, tt.wantNames)
			}
		})
	}
}

func flattenNames(nodes []*Node) []string {
	names := make([]string, 0)
	for _, node := range nodes {
		names = append(names, node.Name)
		names = append(names, flattenNames(node.Children)...)
	}
	return names
}
