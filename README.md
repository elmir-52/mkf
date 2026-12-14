# mkf

A lightweight CLI utility written in Go to create files along with any missing parent directories in a single command (`mkdir -p` + `touch` combined).

## Features

- Automatically creates missing parent directories (`0755`).
- Protects existing files from accidental overwriting by default.
- Supports force-overwriting with the `-f` flag.
- Accepts multiple file paths in a single invocation.

## Installation

### Option 1 (Homebrew — Mac OS and Linux)

```bash
brew install elmir-52/tap/mkf
```

### Option 2 (Using `go install`)

```bash
go install github.com/elmir-52/mkf@latest
```

### Option 3 (Build from Source)

**Mac OS and Linux**

```bash
git clone https://github.com/elmir-52/mkf.git
cd mkf
go build -o mkf .
sudo mv mkf /usr/local/bin/
```

**Windows**

```bash
git clone https://github.com/elmir-52/mkf.git
cd mkf
go build -o mkf.exe .
```
*(On Windows move the executable `mkf.exe` to a folder in your `PATH`.)*

## Usage

```bash
mkf [-f] <file_path>...
```

### Examples

Create a file inside nested directories:

```bash
mkf path/to/nested/file.go
```

Create multiple files at once:

```bash
mkf src/main.go src/utils/helper.go README.md
```

Overwrite an existing file using `-f`:

```bash
mkf -f path/to/existing/file.txt
```

## License

MIT
