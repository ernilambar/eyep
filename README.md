# eyep

Inspect geographical and network details for an IP address or your local machine.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/eyep?label=release&color=blue)](https://github.com/ernilambar/eyep/releases/latest)
[![CI status](https://img.shields.io/github/actions/workflow/status/ernilambar/eyep/test.yml?branch=main&label=CI)](https://github.com/ernilambar/eyep/actions/workflows/test.yml)
[![Supported platforms](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%2015%2B-blue)](#install)
[![License](https://img.shields.io/github/license/ernilambar/eyep?label=license&color=blue)](LICENSE)

## Install

**Homebrew** (macOS):

```sh
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install eyep
```

**Prebuilt binary** (no runtime dependencies):

```sh
# Linux x86_64
curl -L -o eyep https://github.com/ernilambar/eyep/releases/latest/download/eyep
chmod +x eyep
sudo mv eyep /usr/local/bin/
```

Replace `eyep` in the download URL with `eyep-linux-arm64` or
`eyep-darwin-arm64` for other platforms.

## Usage

```sh
eyep                    # Human-readable table
eyep -j                 # Raw JSON output for local machine
eyep -j 8.8.8.8         # Raw JSON output for target IP
eyep -j 8.8.8.8 | jq .  # Pretty-printed JSON
eyep -ij4               # IP-only, JSON, forced over IPv4
```

## Flags

| Flag | Long form   | Description                          |
| ---- | ----------- | ------------------------------------ |
| `-i` | `--ip-only` | Print only the IP address            |
| `-j` | `--json`    | Output raw structured JSON           |
| `-4` | `--ipv4`    | Force IPv4 network connection        |
| `-6` | `--ipv6`    | Force IPv6 network connection        |
| `-h` | `--help`    | Display help message                 |
| `-V` | `--version` | Display version information          |

Short flags may be combined, e.g. `-ij4`.

## License

[MIT](LICENSE) © 2026 [Nilambar Sharma](https://www.nilambar.net)
