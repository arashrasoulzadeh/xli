# xli

[![Go Reference](https://pkg.go.dev/badge/github.com/arashrasoulzadeh/xli.svg)](https://pkg.go.dev/github.com/arashrasoulzadeh/xli)
[![Go Report Card](https://goreportcard.com/badge/github.com/arashrasoulzadeh/xli)](https://goreportcard.com/report/github.com/arashrasoulzadeh/xli)
[![CI](https://github.com/arashrasoulzadeh/xli/actions/workflows/ci.yml/badge.svg)](https://github.com/arashrasoulzadeh/xli/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.25%2B-00ADD8?logo=go)](go.mod)

**xli** is a small, fast, single-binary CLI that bundles a handful of everyday tools —
network reachability checks, host/hardware inspection, and shell-pipeline
utilities — behind one consistent interface. Every command shares the same
output formats (`plain`, `json`, `yaml`, `progress`), the same live-refresh
mode, and the same twelve-factor-friendly configuration model, so learning
one command teaches you all of them.

```console
$ xli hardware full --progress
CPU        [████████░░░░░░░░░░░░]  38.1%   RAM        [█████████████████░░░]  84.5%
Disk       [███████████████████░]  97.3%
```

## Table of contents

- [Why xli](#why-xli)
- [Installation](#installation)
- [Quick start](#quick-start)
- [Command reference](#command-reference)
  - [Global flags](#global-flags)
  - [`net` — network](#net--network)
  - [`pipe` — shell pipelines](#pipe--shell-pipelines)
  - [`security` — security](#security--security)
  - [`os` — operating system info](#os--operating-system-info)
  - [`hardware` — hardware info](#hardware--hardware-info)
- [Output formats](#output-formats)
- [Live refresh: `--every` / `-w`](#live-refresh---every---w)
- [Configuration (environment variables)](#configuration-environment-variables)
- [Twelve-factor compliance](#twelve-factor-compliance)
- [Project layout](#project-layout)
- [Development](#development)
- [Keeping the docs in sync](#keeping-the-docs-in-sync)
- [Contributing](#contributing)
- [License](#license)

## Why xli

- **One binary, one mental model.** Every command is a thin wrapper around a
  small, well-tested `internal/` package; every command renders its result
  the same way, through the same `--format`/`--progress`/`--every` flags.
- **Scriptable by default.** `--format json`/`--format yaml` give you a
  single, always-valid document — never a stream of concatenated objects —
  so `jq`, `yq`, and friends work without surprises.
- **Pipeline-native.** `xli echo` reads args or stdin line-by-line, so it
  streams through `tail -f`, slow producers, and interactive terminals alike
  instead of hanging until the whole input closes.
- **Live dashboards for free.** Any command can be re-run on an interval with
  the screen cleared between runs (`--every`/`-w`), turning a one-shot report
  into a `watch(1)`-style live view — including the `--progress` bar grid.
- **Twelve-factor from the ground up.** Config via flags with environment
  fallbacks, structured logs to stdout/stderr, graceful shutdown on
  `SIGINT`/`SIGTERM`, no local state between invocations. See
  [Twelve-factor compliance](#twelve-factor-compliance).

## Installation

### Go install (requires Go 1.25+)

```console
$ go install github.com/arashrasoulzadeh/xli@latest
```

### Build from source

```console
$ git clone https://github.com/arashrasoulzadeh/xli.git
$ cd xli
$ make build      # produces ./xli
$ ./xli --help
```

### ICMP ping without root

`xli ping` opens a raw ICMP socket, which needs elevated privileges. Grant the
built binary `CAP_NET_RAW` once instead of running it (or `go run`) with
`sudo` every time:

```console
$ make setcap      # builds, then: sudo setcap cap_net_raw+ep ./xli
$ ./xli ping example.com
```

## Quick start

```console
$ xli --help                       # every command, grouped
$ xli watch example.com            # poll a URL until it goes down, or Ctrl+C
$ xli ping example.com             # one ICMP echo, round-trip latency
$ echo "hello" | xli echo --color red
$ xli hardware full --progress    # CPU/RAM/disk as a bar grid
$ xli hardware full --progress -w=500   # ...refreshed twice a second
```

## Command reference

### Global flags

These are registered once on the root command and inherited by every
subcommand — see [`cmd/root.go`](cmd/root.go).

| Flag | Default | Description |
|---|---|---|
| `--format` | `plain` | Output format: `plain`, `json`, `yaml`, or `progress`. See [Output formats](#output-formats). |
| `--progress` | `false` | Shorthand for `--format=progress`. Wins over `--format` if both are set. |
| `-w`, `--every` | *(off)* | Re-run the command on an interval, clearing the terminal between runs, like `watch(1)`. Bare `-w` means 1000ms; a custom value needs `=` (`-w=300` or `--every=300`) — see [Live refresh](#live-refresh---every---w). |
| `-h`, `--help` | | Help for any command. |

### `net` — network

#### `xli watch [url/ip]`

Polls a URL or IP on an interval and reports state transitions (up/down).
Stops immediately — not after the current poll's timeout — on
`SIGINT`/`SIGTERM`.

```console
$ xli watch example.com
https://example.com is up

$ xli watch example.com --interval 5s --keep-saying-online
$ xli watch 10.0.0.1 --exit-on-fail=false   # keep running even when down
$ xli watch example.com --format json
{"destination":"https://example.com","up":true}
```

| Flag | Default | Description |
|---|---|---|
| `--interval` | `1s` (`XLI_WATCH_INTERVAL`) | Polling interval. |
| `--exit-on-fail` | `true` | Exit (code 1) the moment the target is down. |
| `--keep-saying-online` | `false` | Report every check while up, not just on state change. |

Reachability is checked over HTTP first; for a bare IP with no web server, it
falls back to an unprivileged OS `ping` (see
[`internal/checker`](internal/checker)) — a composable `Checker` strategy,
not a special case, so a new strategy (e.g. a TCP port check) is a new type,
not an edit to this one.

#### `xli ping [url/ip]`

Sends a single ICMP echo and reports the round-trip latency. Needs
`CAP_NET_RAW` or root — see [Installation](#installation).

```console
$ xli ping example.com
23ms

$ xli ping example.com --format json
{"destination":"https://example.com","latency_ms":23}
```

### `pipe` — shell pipelines

#### `xli echo [text]`

Echoes its arguments, or — with none given — every line read from stdin, as
it arrives (not buffered until the stream closes), optionally colored.

```console
$ xli echo hello world
hello world

$ echo "hi" | xli echo
hi

$ tail -f app.log | xli echo --color red      # live-colorized log tail

$ xli echo hello --color red,blue             # gradient between two colors

$ xli echo hi --format json
{"text":"hi"}

$ printf "a\nb\nc\n" | xli echo --format json  # one valid JSON array, not NDJSON
[{"text":"a"},{"text":"b"},{"text":"c"}]
```

| Flag | Default | Description |
|---|---|---|
| `--color` | *(none)* | Wrap plain-text output in an ANSI color (`black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`), or a gradient between two as `from,to` (e.g. `red,blue`). |

`--color` never affects `--format json`/`yaml` output — those stay plain
data (`color` is included as a field, but the text itself carries no escape
codes), since color is a terminal presentation detail, not data.

With `--format json`/`yaml`, multi-line stdin input is collected into a
single valid array (`[{"text":"a"},{"text":"b"}]`) rather than one document
per line — a stream of concatenated JSON objects isn't valid JSON under a
normal single parse. `plain`/`--color` output keeps streaming line-by-line,
since that's what lets it work against an open-ended source like `tail -f`.

### `security` — security

#### `xli totp [secret]`

Generates the current RFC 6238 time-based one-time password for a
base32-encoded secret (the format authenticator apps use) — implemented with
only the standard library (`crypto/hmac` + `crypto/sha1`/`sha256`/`sha512`),
since HMAC-truncation doesn't justify an external dependency. Verified
against the official RFC 6238 Appendix B test vectors (all three hash
algorithms) in [`tests/security_test.go`](tests/security_test.go).

Like `echo`, it takes its input as an argument or one-per-line from stdin, so
`cat secrets.txt | xli totp` batch-generates a code per account.

```console
$ xli totp GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ
577463 (expires in 14s)

$ xli totp "gezd gnbv gy3t qojq gezd gnbv gy3t qojq"   # spaces/lowercase tolerated
577463 (expires in 14s)

$ xli totp GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ --format json
{"code":"577463","expires_in_seconds":14}

$ cat secrets.txt | xli totp --format json    # one valid JSON array, one code per line
[{"code":"577463","expires_in_seconds":14},{"code":"...","expires_in_seconds":14}]
```

| Flag | Default | Description |
|---|---|---|
| `--hash` | `sha1` | HMAC hash algorithm: `sha1`, `sha256`, or `sha512`. |
| `--digits` | `6` | Number of digits in the generated code (1–10). |
| `--period` | `30s` | Time step between codes. |
| `--at` | *(now)* | Generate the code for a specific unix timestamp instead of now — useful for testing/debugging against known vectors. |

### `os` — operating system info

```console
$ xli os --help
```

| Command | Description |
|---|---|
| `xli os name` | OS/platform name. |
| `xli os version` | Platform version, kernel version, and architecture. |
| `xli os full` | Everything above, plus hostname, uptime, boot time, and process count. |

```console
$ xli os name
darwin (darwin)

$ xli os version
26.5 (kernel 25.5.0, arm64)

$ xli os full --format yaml
hostname: my-machine.local
os: darwin
platform: darwin
platform_family: Standalone Workstation
platform_version: "26.5"
kernel_version: 25.5.0
kernel_arch: arm64
uptime_seconds: 3407406
boot_time: 1779967047
processes: 840
```

### `hardware` — hardware info

```console
$ xli hardware --help
```

| Command | Description |
|---|---|
| `xli hardware cpu` | Model, logical core count, clock speed (averaged across every reported core — not just the first), and usage %. |
| `xli hardware ram` | Total/used/free memory (MB) and usage %. |
| `xli hardware hard` | Root filesystem usage (GB) and usage %. |
| `xli hardware devices` | Every mounted partition: device, mountpoint, filesystem type. |
| `xli hardware full` | CPU + RAM + Disk + Devices combined into one report. |

```console
$ xli hardware cpu
cpu: Apple M1 Pro, 8 logical cores, 3228MHz, 34.0% used

$ xli hardware ram --format json
{"total_mb":16384,"used_mb":12120,"free_mb":118,"used_percent":73.98}

$ xli hardware hard
disk /: 444.3GB used / 460.4GB total (96.5%)

$ xli hardware devices
/dev/disk3s1s1 -> / (apfs)
devfs -> /dev (devfs)
...

$ xli hardware full
cpu: Apple M1 Pro, 8 logical cores, 3228MHz, 34.0% used
ram: 12120MB used / 16384MB total (74.0%)
disk /: 444.3GB used / 460.4GB total (96.5%)
/dev/disk3s1s1 -> / (apfs)
...
```

`cpu`, `ram`, and `hard` each expose a bounded 0–100% metric and implement
`output.ProgressSource`, so `--format=progress` (or `--progress`) renders
them as bars automatically — see [Output formats](#output-formats).
`devices` doesn't: a partition list isn't a single bounded value, so it's
left out of the bar grid rather than inventing a meaningless one.

## Output formats

Every command renders through the same [`internal/output`](internal/output)
machinery, selected by the global `--format` flag:

| Format | What you get |
|---|---|
| `plain` (default) | Human-readable text, one line (or a small block) per result. |
| `json` | A single valid JSON document: one object for a single result, one array if a command reports several (e.g. `echo` reading multi-line stdin). |
| `yaml` | The same shape as `json`, rendered as YAML. |
| `progress` | A grid of progress bars (2 per row), for any command whose result implements `output.ProgressSource` (currently `hardware cpu`/`ram`/`hard`/`full`). Anything else returns a clear error instead of guessing. |

```console
$ xli hardware full --format json
{"cpu":{...},"ram":{...},"disk":{...},"devices":[...]}

$ xli hardware full --progress
CPU        [████████░░░░░░░░░░░░]  38.1%   RAM        [█████████████████░░░]  84.5%
Disk       [███████████████████░]  97.3%

$ xli os name --progress
Error: this command has no progress bars to show; use --format=plain|json|yaml
```

## Live refresh: `--every` / `-w`

Any command — not just `watch` — can be re-run on an interval with the
terminal cleared between runs, `watch(1)`-style:

```console
$ xli hardware full --progress -w              # every 1000ms (the default)
$ xli hardware full --progress -w=500          # every 500ms
$ xli hardware full --progress --every=500     # same, long form
```

`-w`'s value is optional (`NoOptDefVal`), which means a space-separated
value is **not** consumed as its argument — the same well-known limitation
GNU tools have with optional-value flags (e.g. `ls --color[=WHEN]`). Use
`=`: `-w=300` or `--every=300`, not `-w 300`.

`--every` stops cleanly on `SIGINT`/`SIGTERM` — including mid-check, not
just between ticks (see [`internal/checker`](internal/checker) and
[`internal/rerun`](internal/rerun)).

## Configuration (environment variables)

Per twelve-factor, anything that varies between environments is
configurable via environment variable, not hardcoded — see
[`internal/env`](internal/env). Precedence is always **explicit flag >
environment variable > built-in default**.

| Variable | Default | Affects |
|---|---|---|
| `XLI_LOG_LEVEL` | `info` | Verbosity of the structured (zap) logger: `debug`, `info`, `warn`, `error`, ... |
| `XLI_PROBE_TIMEOUT` | `5s` | HTTP timeout for `watch`'s reachability check. |
| `XLI_WATCH_INTERVAL` | `1s` | Default value of `watch --interval`. |

```console
$ XLI_LOG_LEVEL=debug xli watch example.com
$ XLI_WATCH_INTERVAL=10s xli watch example.com
```

## Twelve-factor compliance

| Factor | How xli satisfies it |
|---|---|
| **I. Codebase** | One codebase, one repo, tracked in git; this binary is the one deploy artifact. |
| **II. Dependencies** | Everything explicit in [`go.mod`](go.mod)/`go.sum` — no system-wide Go packages assumed, no vendored/ambient dependencies. |
| **III. Config** | Flags first, environment variables as fallback (`XLI_*`, see [above](#configuration-environment-variables)), built-in defaults last. No config ever hardcoded into behavior that should vary by deploy. |
| **IV. Backing services** | N/A — xli talks to arbitrary user-specified network targets and the local OS, not a fixed backing service. |
| **V. Build, release, run** | `go build`/`make build` is the one build step; the resulting binary is the release artifact; running it takes no separate "release" step. |
| **VI. Processes** | Stateless between invocations — no local files, caches, or session state persist across runs. `watch`'s in-memory state-tracking lives only for that one process's lifetime. |
| **VII. Port binding** | N/A — xli is a CLI, not a network service; it makes outbound connections, it doesn't bind a port. |
| **VIII. Concurrency** | A single lightweight process per invocation; `--every` runs additional work on the same process via goroutines/tickers rather than spawning workers. |
| **IX. Disposability** | Fast startup, and graceful shutdown on `SIGINT`/`SIGTERM` via `context.Context` propagated all the way into the in-flight network call — not just between poll ticks (see [`internal/checker`](internal/checker)). |
| **X. Dev/prod parity** | The same binary and flags run identically on a laptop or in CI; no dev-only code paths. |
| **XI. Logs** | Structured logs (zap) written to stdout/stderr as an event stream — never to a file xli manages itself. Command *results* (what you asked for) and *logs* (operational events) are kept separate. |
| **XII. Admin processes** | One-off commands (`os full`, `hardware full`, ...) run via the exact same binary and code paths as everyday use — no separate admin tooling. |

## Project layout

```
cmd/                 # Cobra command definitions — thin: parse flags, call internal/, print the result
  net/                 watch, ping
  pipe/                 echo
  security/             totp
  osinfo/               os name/version/full  (package named osinfo to avoid shadowing stdlib os)
  hardware/             hardware cpu/ram/hard/devices/full
  root.go               root command, global flags, --every orchestration
internal/            # Business logic — reusable, no cobra-specific concerns except internal/cli
  checker/              Checker interface + HTTPChecker/ICMPChecker/FallbackChecker, NormalizeDest, Ping
  totp/                 RFC 6238 time-based one-time passwords (stdlib crypto/hmac only)
  watch/                generic, subject-agnostic polling engine (timing loop only)
  rerun/                generic --every engine: re-run + clear screen until canceled
  report/               up/down state-change tracking, decoupled from rendering
  output/               Result/Printer/Format (plain|json|yaml|progress), Bar/ProgressSource
  ansi/                 color name -> escape code, and RGB gradients between two colors
  cli/                  cobra glue: group/leaf command builders, flag readers, PipeInput/CollectLines
  env/                  XLI_-prefixed environment variable reads with typed fallbacks
  log/                  zap setup, verbosity from XLI_LOG_LEVEL
tests/                # Black-box e2e tests: build the real binary, run it as a subprocess, assert on output
main.go
```

## Development

```console
$ make build                 # -> ./xli
$ go vet ./...
$ go test ./...              # builds the real binary once, runs every e2e test against it
$ go test ./... -run TestDocs # just the "docs match the command tree" check
```

Adding a new command to an existing group means one new file plus one line
of registration — no existing command or group needs to change. Adding a new
group means: a `cmd/<group>/` package exposing `Group *cobra.Group` and
`Commands() []*cobra.Command` (or `NewCommand() *cobra.Command` if it needs
its own subcommands, like `os`/`hardware`), plus one
`cli.RegisterGroup(root, ...)` call in [`cmd/root.go`](cmd/root.go).

## Keeping the docs in sync

[`tests/docs_test.go`](tests/docs_test.go)'s `TestDocs_ReadmeCoversEveryCommand`
walks the real command tree (`xli --help`, which already lists every command
recursively) and fails if any command isn't mentioned anywhere in this file.
That test runs:

- **Locally**, as part of `go test ./...`.
- **In CI**, on every push and pull request — see
  [`.github/workflows/ci.yml`](.github/workflows/ci.yml).
- **At commit time**, if you opt in to the provided hook:

  ```console
  $ make install-hooks   # git config core.hooksPath .githooks
  ```

  which runs the same check before every commit that touches a `.go` file.

Add or rename a command without touching this README, and all three of
those will fail — that's the point.

## Contributing

Issues and pull requests are welcome. Before opening a PR:

```console
$ go build ./... && go vet ./... && go test ./...
```

If you added, renamed, or removed a command or flag, update the relevant
section of this README — [`TestDocs_ReadmeCoversEveryCommand`](tests/docs_test.go)
will fail otherwise (see [above](#keeping-the-docs-in-sync)).

## License

See [LICENSE](LICENSE).
