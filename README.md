# gofs

A small terminal CLI for checking the size of a directory and its immediate subdirectories. It prints human-readable totals, sorts them from largest to smallest, and works well for quick terminal inspection.

## What you get

- **Check the current directory** with no arguments
- **Inspect any directory path** from the command line
- **Human-readable output** for quick inspection
- **Recursive directory totals** so nested files are included
- **No config required**

---

## Install

### Option 1: Download from Releases

Open [Releases](https://github.com/theoldzoom/gofs/releases) and download the file for your system:

| I use...              | Download this file  |
| --------------------- | ------------------- |
| Linux (x86_64)        | `gofs-linux-amd64`  |
| Linux (ARM64)         | `gofs-linux-arm64`  |
| macOS (Intel)         | `gofs-darwin-amd64` |
| macOS (Apple Silicon) | `gofs-darwin-arm64` |

Then make it executable and run it:

```bash
chmod +x gofs-linux-amd64
./gofs-linux-amd64
```

### Option 2: Install to `~/.local/bin`

This installs the latest matching release as `~/.local/bin/gofs`:

```bash
curl -fsSL https://raw.githubusercontent.com/theoldzoom/gofs/master/install.sh | sh
```

If `~/.local/bin` is already in your `PATH`, you can then run:

```bash
gofs
```

### Option 3: Build from source

You need [Go](https://go.dev/) installed.

```bash
git clone https://github.com/theoldzoom/gofs.git
cd gofs
go build -o build/gofs .
./build/gofs
```

## Usage

### Show the current directory summary

```bash
gofs
```

Example formatted output:

```text
40.0 KB  .
25.6 KB  .git
3.3 KB   cmd
1.0 KB   .github
```

### Check another directory

```bash
gofs ~/Downloads
gofs /path/to/directory
```

### What it shows

- The total size of the target directory
- The size of each immediate child directory
- Results sorted from largest to smallest

### Help

```bash
gofs --help
```

Available flags:

- `--help` - show command help

---

## Notes

- Sizes are calculated recursively
- Files inside the target directory count toward the total
- Only directories are listed as separate rows
- The tool is useful for quick disk-usage checks without a heavier UI

---

## Project structure

```text
.
├── cmd/                  # Cobra CLI entrypoint
├── .github/workflows/    # Release automation
├── makefile              # Build and release targets
├── install.sh            # Install latest release to ~/.local/bin
├── main.go
├── go.mod
├── go.sum
└── LICENSE
```

## Tech stack

- [Go](https://go.dev/)
- [Cobra](https://github.com/spf13/cobra) - CLI framework

---

## Contributing

Contributions are welcome.

```bash
git clone https://github.com/theoldzoom/gofs.git
cd gofs
go test ./...
go build -o build/gofs .
./build/gofs
```

Before opening a PR:

- Keep changes focused
- Run `go test ./...`
- Run `go build -o build/gofs .`
- Follow the existing project style

## License

MIT. See [`LICENSE`](LICENSE).
