# Git repositories and history size

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

Who's On First (WOF) data repositories can grow very large over time because their commit histories are long and contain many GeoJSON revisions. This document covers:

* [Minimizing download and clone sizes today](#minimizing-download-and-clone-sizes-today)
* [Possible approaches going forward: sidecar history archives](#possible-approaches-going-forward-sidecar-history-archives)

---

## Minimizing download and clone sizes today

These techniques work with any existing WOF repository **without** rewriting history.

### Blobless partial clones (recommended for everyday work)

```sh
git clone --filter=blob:none https://github.com/whosonfirst-data/whosonfirst-data-admin-ca.git
```

A blobless clone downloads all commits and directory trees, plus the file contents for `HEAD`. Older GeoJSON file versions are fetched lazily from the remote only if you inspect old diffs or check out an earlier commit.

### Shallow clones (recommended for CI, indexing, and builds)

```sh
git clone --depth=1 https://github.com/whosonfirst-data/whosonfirst-data-admin-ca.git
```

A shallow clone fetches only the latest commit snapshot. It is the fastest and smallest option for pipelines such as `wof index` or `wof dist` that only need current records.

To keep an **existing `--depth=1` clone** up to date (do not run this on a full dev clone—it does not reclaim disk space without pruning, and `reset --hard` discards local changes and commits):

```sh
git fetch --depth=1 origin main && git reset --hard origin/main
```

### Comparing `--filter=blob:none` and `--depth=1`

| Option | Commits | Trees | Blobs (file contents) | Best for |
| --- | --- | --- | --- | --- |
| `--filter=blob:none` | All | All | Only `HEAD`; older blobs fetched lazily on demand | Everyday dev |
| `--depth=1` | Latest only | Latest only | Latest only; history is truncated | CI, indexing, builds |

They *can* be combined (`git clone --depth=1 --filter=blob:none <repo-url>`), but on a normal checkout it adds almost no savings because all `HEAD` blobs are still needed. Combining them is mainly useful with `--sparse` / `--no-checkout`, or when you expect to widen history later with `git fetch --depth=N` or `--unshallow`.

### Treeless partial clones

```sh
git clone --filter=tree:0 https://github.com/whosonfirst-data/whosonfirst-data-admin-ca.git
```

Like `--filter=blob:none`, but also defers downloading historical directory trees until needed. Useful for short-lived checkouts where history traversal is unlikely.

### Speeding up existing clones with many files

Rewriting or archiving history does not speed up working-tree operations when there are still hundreds of thousands of files on disk. Run these inside each slow clone (no re-clone required):

```sh
git config feature.manyFiles true
git config core.fsmonitor true
git commit-graph write --reachable --changed-paths
git maintenance start
```

* `feature.manyFiles` enables index v4, `index.skipHash`, and `core.untrackedCache`.
* `core.fsmonitor true` uses Git's built-in daemon on macOS and Windows (Git 2.37+); Linux users typically need Watchman or a hook.
* `--changed-paths` speeds up `git log -- <file>` across long histories.
* `git maintenance start` schedules incremental repacking and commit-graph updates in the background.

If you only need a subset of directories locally, use sparse checkout (pairs well with `--filter=blob:none` on new clones via `--sparse`):

```sh
git sparse-checkout set <path/to/subdir>
# Undo later with: git sparse-checkout disable
```

To diagnose where time is spent:

```sh
GIT_TRACE_PERFORMANCE=1 git status
git count-objects -vH
```

* A high loose-object `count` can be cleaned up with `git maintenance run --task=loose-objects` (or `git gc`).
* Git cannot cleanly convert a full clone into a blobless partial clone in place; once local work is pushed, replacing a bloated clone with `git clone --filter=blob:none <url>` is smaller and faster.

**Sharing these settings in a repo:** Git intentionally ignores committed config files automatically (it only reads `.git/config`, `~/.gitconfig`, and system config). To share them, commit a `.gitconfig` file and have contributors opt in once with:

```sh
git config --local include.path ../.gitconfig
```

Because `git maintenance start` registers a local OS background job (`launchd`/`cron`/Task Scheduler), it must still be run once per machine (for example via a setup script or `Makefile` target).

### Better local pack compression

For routine maintenance, prefer `git maintenance start` (above). Because GeoJSON records typically change in small increments across commits, increasing Git's delta window can shrink local `.git` storage compared to the default window of `10`, **but** running it on very large repositories can be slow and memory-intensive:

```sh
git repack -a -d -f --window=250 --depth=250
git commit-graph write --reachable --changed-paths
```

### Avoiding unnecessary churn

* Use `export.HasChanges` / `export.WriteExportIfChanged` so unchanged records do not get rewritten solely for `wof:lastmodified` or formatting differences.
* When fixing encoding issues (for example with `wof repo fix-types`), leave `-export=false` unless you specifically need to re-export modified records.
* Group bulk updates into a single commit rather than thousands of single-file commits.
* Keep large derived artifacts (Parquet, SQLite, PMTiles) out of Git and distribute them separately.
* If the number of documents in a single repository becomes the bottleneck, consider sharding by region or placetype, or storing the bulk dataset outside Git.

---

## Possible approaches going forward: sidecar history archives

> **Last resort only:** Prefer partial/shallow clones and the working-tree settings above. Because the new orphan root commit contains the exact same file tree, archiving history does **not** fix slowness caused by having many files on disk. Use this approach only if a repository hits hard hosting size limits.

Git requires history inside the active repository to be stored and managed as part of that repository. One way to keep active repositories small long term is to periodically move older history **outside** the active repository into a cold archive (either a read-only archive repo or a `git bundle` sidecar file) and start the active repo from a fresh orphan root commit.

```text
archive-2026:  A ─ B ─ C1
                         \
archive-2027:             R1 ─ D ─ C2
                                     \
active repo:                          R2 ─ E ─ F   (normal clones only fetch this)
```

### Creating an archive cutoff

1. **Tag the cutoff commit**:

   ```sh
   CUTOFF=$(git rev-parse HEAD)
   git tag -a archive-2027 -m "Archive cutoff" "$CUTOFF"
   ```

2. **Freeze history up to `CUTOFF` externally**:

   * *Read-only archive repository*:
     ```sh
     git push archive-remote "$CUTOFF":refs/heads/main
     git push archive-remote archive-2027
     ```
   * *Or a single `git bundle` file* (stored in object storage or GitHub Releases):
     ```sh
     git bundle create repo-archive-2027.bundle archive-2027
     ```
     Avoid `--all` here—it bundles unrelated local branches, old tags, stashes, and `refs/replace/*` refs along with the cutoff history.

3. **Create a new orphan root commit** containing the exact same tree as `CUTOFF`:

   ```sh
   NEW_ROOT=$(git commit-tree "$CUTOFF^{tree}" -m "Initial commit (history archived at $CUTOFF)")
   ```

   Record the cutoff SHA (and archive location) in the commit message or a small manifest file listing `{year, new_root, archive_tip, bundle_url}` so each epoch is easy to trace.

4. **Reset `main`, remove the cutoff tag, prune, and force-push**:

   Do **not** push `archive-2027` to `origin`, and delete it locally before running `git gc`—otherwise the old history stays reachable and will not be pruned.

   ```sh
   git checkout main
   git reset --hard "$NEW_ROOT"
   git tag -d archive-2027
   git reflog expire --expire=now --all
   git gc --prune=now --aggressive
   git push --force origin main
   ```

   *(To keep a window of recent commits instead of starting flat, graft the first kept commit onto `NEW_ROOT` with `git replace --graft` and run `git filter-repo --force` before force-pushing.)*

### Updating an existing checkout after an archive event

* **Clean checkout**:
  ```sh
  git fetch --prune --prune-tags origin
  git checkout main
  git reset --hard origin/main
  git reflog expire --expire=now --all
  git gc --prune=now
  ```
* **Uncommitted local changes**:
  ```sh
  git stash push -u
  git fetch --prune --prune-tags origin
  git reset --hard origin/main
  git stash pop
  ```
* **Local commits on a branch**:
  ```sh
  git fetch --prune --prune-tags origin
  git rebase --onto origin/main <old-base> my-branch
  ```

### Reconnecting archived history locally on demand

Anyone who needs `git log` or `git blame` across archive boundaries can fetch the archive into a durable local ref (do not rely on `FETCH_HEAD`, which is eligible for `git gc`) and stitch it back locally with `git replace --graft`:

```sh
git fetch /path/to/repo-archive-2027.bundle refs/tags/archive-2027:refs/archives/2027
ARCHIVE_TIP=$(git rev-parse refs/archives/2027)
NEW_ROOT=$(git rev-list --max-parents=0 origin/main)
git replace --graft "$NEW_ROOT" "$ARCHIVE_TIP"
```

This process is chainable across multiple yearly archives (`R2 -> C2`, `R1 -> C1`), **provided you fetch and pin every intermediate archive bundle** into its own local ref (for example `refs/archives/2026`). To remove the local stitch later:

```sh
git replace -d "$NEW_ROOT"
```

### Tradeoffs to keep in mind

* **Rewrites commit SHAs**: existing links to old commits and open pull requests based on the old history break and need to be rebased or re-cloned.
* **Server-side refs on GitHub**: `refs/pull/*` keeps old commits reachable on GitHub's servers indefinitely even after force-pushing `main`.
* **Does not reduce working-tree size**: `NEW_ROOT` has the same number of files as `CUTOFF`, so everyday `git status`/`git diff` speed still depends on the settings above.
* **Replacements stay local**: `git replace` writes to `refs/replace/*` and is not pushed by default, so normal clones remain small.
* **Keep archive tips referenced**: fetching into `refs/archives/<year>` keeps stitched commits safe across `git gc`.
