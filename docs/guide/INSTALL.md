# Installation and upgrades

## Supported platforms

| Platform | Support |
|---|---|
| macOS on Apple Silicon (arm64) | release binary |
| Linux amd64 and arm64 | release binary, glibc 2.36 or newer (Debian 12, Ubuntu 22.04, RHEL 9) |
| Windows | through WSL with the Linux binary; no native build |
| macOS on Intel | not supported: ONNX Runtime ships no prebuilt library for it |

## Install script

```bash
curl -fsSL https://raw.githubusercontent.com/skromesch/docgraph/main/install.sh | sh
```

The script picks the archive for the machine, compares its SHA-256 with `checksums.txt` of the release, and stops when they differ. The binary goes to `~/.local/bin`, or to `/usr/local/bin` for root. It needs `tar`, `curl` or `wget`, and `sha256sum` or `shasum`.

| Flag | Environment variable | Meaning |
|---|---|---|
| `--version v0.1.0` | `DOCGRAPH_VERSION` | install this release in place of the latest |
| `--dir DIR` | `DOCGRAPH_INSTALL_DIR` | target folder of the binary |
| `--no-model` | | skip the model download at the end |

Piped into `sh`, pass flags after `-s --`: `curl -fsSL … | sh -s -- --no-model`.

## Model and runtime download

Semantic search needs two artifacts, about 600 MB together. `docgraph model pull` fetches whatever is missing:

- the ONNX export of `multilingual-e5-base` and its tokenizer, from Hugging Face, into `~/.cache/docgraph/onnx/`;
- the ONNX Runtime library, from Microsoft's GitHub release, into `~/.cache/docgraph/lib/`.

Both are pinned to a revision and verified; a file that does not match is discarded. They are shared by every project of the user.

### Machines without internet access

Run `docgraph model pull` on a connected machine with the same OS and CPU, then copy `~/.cache/docgraph` to the offline one. A different location works too: point `DOCGRAPH_MODEL_DIR` and `DOCGRAPH_LIB_DIR` at the copied `onnx` and `lib` folders.

## Upgrading

Run the install script again. It writes the new binary next to the old one and renames it, so a running server is not disturbed; it keeps the old version until the client restarts it.

The index survives an upgrade. When the new version chunks documents differently, the next sync processes every document once and reuses the cached vectors of unchanged text.

## Uninstalling

Delete the binary, `~/.cache/docgraph`, and the `.docgraph/` folder of each project. Remove the server from the client as well: `claude mcp remove docgraph`.
