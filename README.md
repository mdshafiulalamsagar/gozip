<p align="center">
  <img src="assets/banner.svg" alt="gozip banner" width="100%">
</p>

**gozip** is a small command-line zip tool written in pure Go.
It uses only the Go standard library (`archive/zip` and friends) and has zero third-party dependencies.

---

## Features

- Create zip archives from files or folders.
- Extract zip archives to any folder.
- List entries inside a zip without extracting.
- Show summary statistics (original size, compressed size, saved percent).
- Verify every entry's CRC32 to detect corrupted archives.
- Update an existing zip by adding new files or replacing old ones.
- Delete specific entries from a zip by name.
- Adaptive compression: already-compressed files (`.jpg`, `.mp4`, `.zip`, etc.) are stored without Deflate to save CPU and time.
- Progress bar for `create` and `extract` when `-p` is passed.
- Safety checks to prevent Zip Slip path traversal attacks.
- Colored terminal output that can be disabled with `NO_COLOR` or forced with `FORCE_COLOR=1`.

---

## Requirements

- Go 1.22 or newer.

No other tools are required.

---

## Installation

### Build from source

```bash
git clone https://github.com/mdshafiulalamsagar/gozip.git
cd gozip
go build -o gozip .
```

Then either move the `gozip` binary into a directory on your `PATH`, or run it with `./gozip`.

### Install with `go install`

```bash
go install github.com/mdshafiulalamsagar/gozip@latest
```

Make sure `$HOME/go/bin` is on your `PATH`.

---

## Usage

### Create a zip archive

```bash
gozip create <dest.zip> <file1> [file2 ...]
gozip create -p <dest.zip> <folder>
```

Example:

```bash
gozip create backup.zip notes.txt photos/
```

The stored name inside the zip follows these rules:

- A single file is stored under its base name only (its parent folder is dropped).
- A folder is stored under `<foldername>/...`.

### Extract a zip archive

```bash
gozip extract <source.zip> <destDir>
gozip extract -p <source.zip> <destDir>
```

Example:

```bash
gozip extract backup.zip ./restored
```

### List entries

```bash
gozip list <source.zip>
```

Prints the name, original size, compressed size, and compression method of each entry.

### Show summary info

```bash
gozip info <source.zip>
```

Shows total file count, total original size, total compressed size, saved bytes, and saved percent.

### Verify integrity

```bash
gozip verify <source.zip>
```

Reads every entry end-to-end and reports any CRC mismatch or read error.

### Update an existing zip

```bash
gozip update <target.zip> <file1> [file2 ...]
```

Adds new files or replaces existing entries with the same name.
Names are matched using the same rules as `create`.

### Delete entries

```bash
gozip delete <target.zip> <name1> [name2 ...]
```

Names must match the entry names stored inside the zip exactly. For example:

```bash
gozip delete backup.zip notes.txt
gozip delete backup.zip photos/old.jpg
```

### Show version

```bash
gozip version
```

### Show help

```bash
gozip help
```

---

## Global options

| Option | Description |
| --- | --- |
| `-p`, `--progress` | Show progress bar during `create` and `extract` |

---

## Environment variables

| Variable | Effect |
| --- | --- |
| `NO_COLOR` | If set to any non-empty value, all colors are disabled. |
| `FORCE_COLOR` | If set to a non-empty value other than `0`, colors are forced on. |

---

## How it works
<p align="center">
  <img src="assets/workflow.svg" alt="gozip workflow diagram" width="100%">
</p>

- **Zip creation and extraction** use the standard library `archive/zip` package.
- **Adaptive compression** checks the file extension. Files that are already compressed are written with `zip.Store`, everything else with `zip.Deflate`.
- **Update and delete** work by writing a temporary zip in the same directory, copying the entries that should stay (without recompressing, via `CreateRaw` and `OpenRaw`), then atomically replacing the original file with `os.Rename`.
- **Zip Slip protection** skips any entry whose path contains `..` while creating or extracting.
- **Progress** counts uncompressed bytes, so the total always matches the actual work. Fancy bars are shown only when stderr is a terminal.

---

## Project structure

```
gozip/
  go.mod
  main.go               CLI entry point and command dispatch
  ui.go                 Banner, colors, version
  zipcore/
    zipcore.go          Core zip logic
    zipcore_test.go     Unit tests
```

---

## Running tests

```bash
go test ./...
```

The tests cover:

- Creating a zip from files
- Extracting a zip and checking file content
- Adaptive compression (Deflate vs Store)
- Adding and replacing entries with `UpdateZip`
- Deleting existing and missing entries

---

## Contributing

Contributions are welcome. Please follow these steps:

1. Fork the repository.
2. Create a new branch for your feature or bug fix:
   ```bash
   git checkout -b feature/my-new-feature
   ```
3. Write code and tests.
   - Keep using the Go standard library only. Do not add third-party packages.
   - Follow `gofmt` formatting.
   - Add unit tests for new behavior.
4. Run all checks before pushing:
   ```bash
   gofmt -w .
   go vet ./...
   go test ./...
   go build -o gozip .
   ```
5. Commit with a clear message and open a pull request.

### Code style

- No external dependencies.
- Small, focused functions.
- Clear, simple English comments that explain why, not only what.
- Return errors instead of panicking.
- Keep the CLI output and `zipcore` logic separate.

### Reporting issues

When opening an issue, include:

- The command you ran.
- The exact error output.
- Your Go version (`go version`) and OS.
- A minimal sample zip or input files if the issue is about a specific archive.

---

## Roadmap

- [ ] Mobile build using `gomobile` for Android and Termux usage.
- [ ] Parallel compression for folders with many files.
- [ ] Optional password-based encryption implemented without external packages.
- [ ] Support for additional archive formats (tar, tar.gz).

---

## License

This project is licensed under the MIT License. See the `LICENSE` file for details.

---

## Author

Md Shafiul Alam Sagar
GitHub: https://github.com/mdshafiulalamsagar