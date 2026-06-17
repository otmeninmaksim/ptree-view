package proctree

import (
	"fmt"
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
