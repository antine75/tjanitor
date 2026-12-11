# tjanitor

Small Go CLI that removes old scratch directories from a temp location. I wrote it
to stop CI workspaces and RPC test harnesses from piling up on a shared box.

## What it does

- Walks the immediate children of the directory you pass in.
- Only considers directories, plain files are ignored.
- Compares each directory's modification time against `--ttl` (default `24h`).
- Prints the plan first, and deletes nothing unless `--dry-run` is absent.
- Optional `--health-url` check: if the RPC endpoint does not answer with a 2xx,
  the run stops before anything is touched.

## Usage

```sh
go install github.com/antine75/tjanitor@latest
tjanitor /tmp --ttl 24h --dry-run
tjanitor /tmp --ttl 6h --json
```

Sample plan output:

```
49.5h	18342 bytes	/tmp/run-8821
31.0h	4096 bytes	/tmp/run-8830
dry run: 2 directories would be removed
```

## Edge cases worth knowing

- A symlinked directory is not followed; it shows up as a file and is skipped.
- Directories younger than the TTL are never listed, even with `--dry-run`.
- Unreadable children are skipped instead of aborting the whole run.
- The root itself is never removed, only its children.
- TTL must be greater than zero, otherwise the command exits with code 2.

## Exit codes

- `0` plan printed or cleanup finished
- `1` filesystem error
- `2` bad flags or arguments
- `3` health check failed

## Tests

```sh
go test ./...
```
