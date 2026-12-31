# log-analyzer

CLI and interactive TUI tool in Go for analyzing structured and unstructured log files, folders (including `.gz` archives), and piped `stdin`. Built with **Clean Architecture** and **Bubble Tea v2** (`charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/lipgloss/v2`).

## Architecture

```text
cmd/log-analyzer/             Composition root & entrypoint
internal/
  domain/                     Core entities, query DSL parser, ports (stdlib only)
  usecase/                    Load, Filter, Frequency, and Export use cases
  infrastructure/
    parser/                   JSON, Logfmt, CLF/Combined, Syslog, Plain parsers
    source/                   File/folder discovery, .gz support, streaming reader
    exporter/                 JSON, JSONL, CSV, Markdown, Raw, Table exporters
  presentation/
    cli/                      Cobra CLI (search, stats, inspect, export, tui)
    tui/                      Bubble Tea v2 interactive explorer
testdata/logs/                Sample logs across all supported formats
```

Dependency rule:
- `domain` imports only the Go standard library.
- `usecase` imports only stdlib and `domain`.
- `presentation` imports `domain` and `usecase` (never `infrastructure`).
- `infrastructure` implements `domain` port interfaces.

## Installation / Build

```bash
go build -o bin/log-analyzer ./cmd/log-analyzer
```

## Supported Log Formats

Auto-detected per line:
- **JSON** (single-line objects, nested fields flattened with dot notation, exact integers preserved)
- **CLF / Combined** (Apache/Nginx access logs, HTTP status mapped to `INFO`/`WARN`/`ERROR`)
- **Syslog** (RFC 5424 and RFC 3164, facility/severity extraction + inline `key=value`)
- **Logfmt** (`key=value`, quoted strings, optional leading timestamp)
- **Plain** (fallback with opportunistic timestamp, level, and inline `key=value` extraction)

## CLI Usage

Launch interactive TUI directly on a file or folder:

```bash
log-analyzer testdata/logs
log-analyzer tui testdata/logs --level ERROR,WARN
```

### Search & Grep

```bash
log-analyzer search testdata/logs --level ERROR
log-analyzer search testdata/logs --grep "timeout|500" -o grep
log-analyzer search testdata/logs -k 'http.status>=500'
log-analyzer search testdata/logs -q "level:error,warn service=billing /timeout/"
cat testdata/logs/app.jsonl | log-analyzer search -k user.role=admin
```

### Inspect a Single Log Line

```bash
log-analyzer inspect testdata/logs/app.jsonl --line 4
log-analyzer inspect testdata/logs/app.jsonl --id 1
```

### Frequency Analysis

```bash
log-analyzer stats testdata/logs --top 5
log-analyzer stats testdata/logs --field service -o table
log-analyzer stats testdata/logs -o json --out-file stats.json
```

### Export Queries & Reports

Supported export formats: `json`, `jsonl` (`ndjson`), `csv`, `markdown` (`md`), `raw` (`grep`/`text`), `table`.

```bash
log-analyzer export testdata/logs -q "level:error,warn" -f json -o errors.json
log-analyzer export testdata/logs -k 'status>=400' -f csv -o http-errors.csv
log-analyzer export testdata/logs --type stats -f markdown -o report.md
log-analyzer export testdata/logs -g "panic|timeout" -f jsonl -o matches.jsonl
```

## Query DSL

Use with `-q` / `--query` in the CLI or `:` inside the TUI:

- `level:error,warn` / `lvl:info`
- `minlevel:warn` / `level>=warn`
- `format:json,logfmt` / `fmt:clf`
- `source:access` / `file:app.jsonl`
- `/regex/` or `/regex/i`
- `key=val`, `key!=val`, `key~=substring`, `key=~regex`
- `key>N`, `key>=N`, `key<N`, `key<=N` (numeric comparison with lexical fallback)
- `key:*` or `exists:key`
- Bare or quoted text terms for full-text search

## TUI Keybindings

| Key | Action |
| --- | --- |
| `↑/k`, `↓/j` | Move cursor / scroll |
| `enter` | Open dedicated Log Detail view / drill down in Frequency |
| `esc` / `backspace` | Return from Log Detail view / close modal |
| `p` / `←`, `n` / `→` | Previous / next log entry in Log Detail view |
| `tab` | Switch between Logs and Frequency Analysis tabs |
| `←/h`, `→/l` | Switch panel in Frequency tab (`enter` drills down) |
| `/` | Text search modal |
| `g` | Greppable regex search modal |
| `=` | Add `key=value` filter modal |
| `:` | Unified query DSL modal |
| `1`–`6` / `0` | Toggle `TRACE`–`FATAL` / clear levels |
| `i` / `v` | Toggle case sensitivity / invert match (`grep -v`) |
| `f` | Focus interactive Filter Bar (`←/→` select chip or Reset, `enter`/`x`/`bksp` remove) |
| `c` | Reset all filters (or click `[↺ Reset (c)]` / any filter `×`) |
| `e` | Open export modal (Logs or Frequency Report) |
| `?` / `q` | Help overlay / quit |

## CI/CD & Releases

GitHub Actions workflows live in `.github/workflows/`:

- **`ci.yml`** (on `push` / `pull_request` to `main` and manual dispatch):
  - Checks `gofmt`, enforces Clean Architecture import boundaries, runs `go vet ./...` and `go test -race` with coverage.
  - Cross-compiles `linux`, `darwin`, and `windows` (`amd64` and `arm64`).
- **`release.yml`** (on `v*` tag push or manual `workflow_dispatch`):
  - Runs `go vet` and `go test -race` before creating any tag.
  - When dispatched manually, creates and pushes an annotated SemVer Git tag using either the selected `bump` (`patch`, `minor`, `major`) or an explicit `version` (e.g. `v1.0.0`), with optional `prerelease`.
  - Cross-compiles all 6 targets with version metadata (`log-analyzer --version` / `log-analyzer version`), packages `.tar.gz` / `.zip` archives with `README.md` and `LICENSE`, generates `checksums.txt` (SHA-256), and publishes the GitHub Release.

Create a release manually from GitHub **Actions → Release → Run workflow**, or by pushing a tag:

```bash
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```
