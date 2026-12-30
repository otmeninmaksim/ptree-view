# ptree-view

A small Go command that reads the process table from `/proc` and prints a tree. It can filter by process name and limit how deep the tree goes. The code uses only the Go standard library, so it is a good project for learning how `/proc`, maps, and recursive rendering fit together.

## Quick start

```sh
go install github.com/otmeninmaksim/ptree-view/cmd/ptree@latest
ptree --name node --depth 3
```

For a local checkout:

```sh
go run ./cmd/ptree --name node --depth 3
```

## Flags

| Flag | Default | What it does |
| --- | --- | --- |
| `--name` | empty | Case-insensitive substring match on the process name. Empty shows every process. |
| `--depth` | `0` | Maximum depth from each root. `0` means no limit. Negative values are rejected. |
| `--proc` | `/proc` | Path to the procfs mount. Useful for tests and for other Linux layouts. |

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | Tree rendered successfully. |
| `1` | Could not read the process table or write output. |
| `2` | Bad flag or negative depth. |

## Sample output

```text
init (1)
|- node (812)
|  |- node (813)
|  |- node (814)
|- sshd (640)
```

The filter keeps the ancestors of matching processes, so you can still see where a match sits in the tree. Depth is counted from each root: roots are depth `0`, their children are depth `1`, and so on. A process can disappear while the command is reading `/proc`; those entries are skipped instead of stopping the whole run.

## Common mistakes

- `--depth 1` still shows each root, plus its direct children.
- A name filter can include non-matching ancestors in the output.
- `/proc` may need a different path inside containers.

## Tests

```sh
go test ./...
go vet ./...
```

Tests build temporary procfs directories, so they do not depend on the machine's running processes. The table tests cover names with spaces, names with brackets, missing fields, depth limits, and name filtering.
