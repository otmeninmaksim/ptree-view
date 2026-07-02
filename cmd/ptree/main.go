package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/otmeninmaksim/ptree-view/internal/proctree"
)

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ptree", flag.ContinueOnError)
	fs.SetOutput(stderr)
	name := fs.String("name", "", "case-insensitive process name filter")
	depth := fs.Int("depth", 0, "maximum tree depth from roots; 0 means unlimited")
	root := fs.String("proc", "/proc", "procfs mount point")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *depth < 0 {
		fmt.Fprintln(stderr, "depth must be zero or greater")
		return 2
	}
	procs, err := proctree.Load(*root)
	if err != nil {
		fmt.Fprintf(stderr, "load process table: %v\n", err)
		return 1
	}
	roots := proctree.Build(procs)
	roots = proctree.Filter(roots, proctree.Options{Name: *name, MaxDepth: *depth})
	if err := proctree.Render(stdout, roots); err != nil {
		fmt.Fprintf(stderr, "render tree: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
