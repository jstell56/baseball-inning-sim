# baseball-inning-sim

A lightweight, zero-dependency Go CLI that simulates a baseball half-inning from comma-separated play events read from `stdin`.

## Requirements

- Go **1.27.5** or later

## Usage

Pipe one or more comma-separated half-inning sequences into the CLI (one half-inning per line):

```bash
echo "1b,bb,2b,k,hr,out,out" | go run .
```

Example output:

```text
Bases: [false false false]  Outs: 3  Runs: 4  Hits: 3
```

You can also build a standalone binary:

```bash
go build -o baseball-inning-sim .
./baseball-inning-sim <<< "1b,2b,out,k,out"
```

### Supported Play Actions

Inputs are case-insensitive and ignore surrounding whitespace. Once 3 outs are recorded, the half-inning ends immediately and any remaining actions on that line are ignored.

| Action | Meaning | Effect |
| --- | --- | --- |
| `1b` | Single | Hit; runners advance 1 base, batter to 1st |
| `2b` | Double | Hit; runners advance 2 bases, batter to 2nd |
| `3b` | Triple | Hit; runners advance 3 bases, batter to 3rd |
| `hr` | Home run | Hit; all runners and batter score, bases cleared |
| `bb` | Base on balls (walk) | Batter to 1st; forced runners advance 1 base |
| `hbp` | Hit by pitch | Batter to 1st; forced runners advance 1 base |
| `k` | Strikeout | Outs incremented by 1 |
| `out` | Fielded out | Outs incremented by 1 |

Invalid or empty tokens return an error on `stderr` and cause the CLI to exit with a non-zero status.

## Development & Verification

```bash
# Run unit tests with race detector
go test -race -v ./...

# Run static analysis
go vet ./...

# Check for known Go stdlib/toolchain vulnerabilities (optional CLI)
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

## License

This project is licensed under the [MIT License](LICENSE).