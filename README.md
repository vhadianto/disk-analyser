# disk-analyser

An interactive console disk-usage browser for macOS. Scan a path (or your whole
boot disk), then drill into the tree to see exactly where your space went —
inspired by [`ncdu`](https://dev.yorhel.nl/ncdu) and the navigation feel of
[`dive`](https://github.com/wagoodman/dive).

```
/Users/you
  42.1 GiB  100.0%  /
   18.4 GiB   43.7%  Library/
    9.2 GiB   21.9%  Movies/
    5.1 GiB   12.1%  Downloads/
    ...
```

## Features

- Fast parallel scan (worker pool, bounded I/O concurrency).
- Interactive TUI tree, sorted by size at every level.
- Size bar coloured by magnitude (red >10 GiB, yellow >1 GiB, green >100 MiB).
- Reveal any path in Finder (`r`) or open it (`o`).
- Skips firmlink duplicates (`/System/Volumes/Data` etc.), external mounts,
  symlinks, swap, and Spotlight indexes — so totals match what you'd
  intuitively expect.
- Live progress (bytes / files / dirs / current path) during scan.
- Single static binary, no runtime deps.

## Install

### `go install` (recommended)

```sh
go install github.com/vhadianto/disk-analyser@latest
```

This drops `disk-analyser` into `$(go env GOPATH)/bin` — make sure that's on
your `PATH`. Requires Go 1.26+.

### Pre-built binary

Grab a tarball for your arch from
[GitHub Releases](https://github.com/vhadianto/disk-analyser/releases),
then:

```sh
tar -xzf disk-analyser_*_darwin_arm64.tar.gz
sudo mv disk-analyser /usr/local/bin/
```

### From source

```sh
git clone https://github.com/vhadianto/disk-analyser.git
cd disk-analyser
make install                  # builds and installs to /usr/local/bin
# or: make build               # produces ./bin/disk-analyser
```

## Usage

```sh
disk-analyser              # scan / (you'll want sudo for full coverage)
disk-analyser ~            # scan home dir, no sudo needed
disk-analyser /Users/you/Library
sudo disk-analyser /       # most accurate full-disk scan
disk-analyser -c 32 ~      # tune concurrency
disk-analyser -version
```

### Keybindings

| Key            | Action                       |
| -------------- | ---------------------------- |
| `↑` / `↓`      | Navigate                     |
| `Enter`        | Expand / collapse directory  |
| `r`            | Reveal selected in Finder    |
| `o`            | Open selected (Finder/app)   |
| `q`            | Quit                         |

Mouse is enabled too — click to navigate / expand.

## How it works

1. **Scan** — a worker pool walks the filesystem. Subdirectories are queued
   back into the pool, files have their `stat.Size` accumulated. Symlinks are
   never followed.
2. **Skip list** — the following paths are skipped because they either
   duplicate firmlinked content, belong to other volumes, or aren't user-
   meaningful:
   - `/System/Volumes` (Data is firmlinked under `/Users` etc.)
   - `/Volumes` (external mounts; boot vol mirror)
   - `/dev`, `/private/var/vm` (devices, swap)
   - `/.Spotlight-V100`, `/.fseventsd`, `/.DocumentRevisions-V100`
3. **Aggregate** — after the walk, sizes are propagated up post-order and
   children are sorted by size desc.
4. **Browse** — a [tview](https://github.com/rivo/tview) tree presents the
   result with lazy expansion.

## Limitations / things to know

- **Apparent size, not block size.** Reported sizes use `stat.Size`, matching
  what Finder shows. They will under-count sparse files and don't include
  filesystem overhead.
- **APFS local snapshots are invisible.** If your "missing" disk space isn't
  showing up in the tree, you're likely looking at Time Machine local
  snapshots. Inspect with:
  ```sh
  tmutil listlocalsnapshots /
  # to free them:
  tmutil thinlocalsnapshots / 999999999999 4
  ```
- **macOS only.** Skip list and the reveal/open shortcuts are Mac-specific.
- **Permissions.** Without `sudo`, restricted system dirs will show as
  `(err)` and contribute 0 bytes.

## Development

```sh
make build           # ./bin/disk-analyser
make test            # go test -race ./...
make vet
make fmt
make run ARGS="~"    # build and run against ~
```

### Cutting a release

Releases are produced by [GoReleaser](https://goreleaser.com/):

```sh
make release-snapshot    # build locally without publishing
git tag v0.1.0 && git push --tags
GITHUB_TOKEN=... make release
```

`main.version` is injected at build time from `git describe`.

## License

[MIT](./LICENSE)
