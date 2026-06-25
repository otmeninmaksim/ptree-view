package proctree

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Process struct {
	PID  int
	PPID int
	Name string
}

type Node struct {
	Process
	Children []*Node
}

type Options struct {
	Name     string
	MaxDepth int
}

func Load(root string) ([]Process, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read proc root: %w", err)
	}
	procs := make([]Process, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		stat, err := os.ReadFile(filepath.Join(root, entry.Name(), "stat"))
		if err != nil {
			continue
		}
		proc, err := parseStat(string(stat))
		if err != nil {
			continue
		}
		procs = append(procs, proc)
	}
	sort.Slice(procs, func(i, j int) bool {
		return procs[i].PID < procs[j].PID
	})
	return procs, nil
}

func parseStat(stat string) (Process, error) {
	open := strings.IndexByte(stat, '(')
	close := strings.LastIndexByte(stat, ')')
	if open < 0 || close <= open {
		return Process{}, fmt.Errorf("malformed stat: missing command")
	}
	pid, err := strconv.Atoi(strings.TrimSpace(stat[:open]))
	if err != nil {
		return Process{}, fmt.Errorf("parse pid: %w", err)
	}
	fields := strings.Fields(stat[close+1:])
	if len(fields) < 2 {
		return Process{}, fmt.Errorf("malformed stat: missing ppid")
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		return Process{}, fmt.Errorf("parse ppid: %w", err)
	}
	return Process{PID: pid, PPID: ppid, Name: stat[open+1 : close]}, nil
}

func Build(procs []Process) []*Node {
	nodes := make(map[int]*Node, len(procs))
	order := make([]int, 0, len(procs))
	for _, proc := range procs {
		if _, exists := nodes[proc.PID]; exists {
			continue
		}
		nodes[proc.PID] = &Node{Process: proc}
		order = append(order, proc.PID)
	}
	roots := make([]*Node, 0)
	for _, pid := range order {
		node := nodes[pid]
		parent, ok := nodes[node.PPID]
		if !ok || parent == node {
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}
	sortNodes(roots)
	return roots
}

func sortNodes(nodes []*Node) {
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].PID < nodes[j].PID
	})
	for _, node := range nodes {
		sortNodes(node.Children)
	}
}

func Filter(roots []*Node, opts Options) []*Node {
	name := strings.ToLower(strings.TrimSpace(opts.Name))
	var walk func(*Node, int) *Node
	walk = func(node *Node, depth int) *Node {
		if opts.MaxDepth > 0 && depth > opts.MaxDepth {
			return nil
		}
		filtered := &Node{Process: node.Process}
		for _, child := range node.Children {
			if kept := walk(child, depth+1); kept != nil {
				filtered.Children = append(filtered.Children, kept)
			}
		}
		if name != "" && !strings.Contains(strings.ToLower(node.Name), name) && len(filtered.Children) == 0 {
			return nil
		}
		return filtered
	}
	out := make([]*Node, 0, len(roots))
	for _, root := range roots {
		if kept := walk(root, 0); kept != nil {
			out = append(out, kept)
		}
	}
	return out
}

func Render(w io.Writer, roots []*Node) error {
	bw := bufio.NewWriter(w)
	var walk func(*Node, int)
	walk = func(node *Node, depth int) {
		prefix := strings.Repeat("  ", depth)
		if depth == 0 {
			fmt.Fprintf(bw, "%s%s (%d)\n", prefix, node.Name, node.PID)
		} else {
			fmt.Fprintf(bw, "%s|- %s (%d)\n", prefix, node.Name, node.PID)
		}
		for _, child := range node.Children {
			walk(child, depth+1)
		}
	}
	for _, root := range roots {
		walk(root, 0)
	}
	return bw.Flush()
}
