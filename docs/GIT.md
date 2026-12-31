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

To keep a shallow clone up to date:

```sh
git fetch --depth=1 origin main
git reset --hard origin/main
```

### Treeless partial clones

```sh
git clone --filter=tree:0 https://github.com/whosonfirst-data/whosonfirst-data-admin-ca.git
```

Like `--filter=blob:none`, but also defers downloading historical directory trees until needed. Useful for short-lived checkouts where history traversal is unlikely.

### Better local pack compression

Because GeoJSON records typically change in small increments across commits, increasing Git's delta window can shrink local `.git` storage significantly compared to the default window of `10`:

```sh
git repack -a -d -f --window=250 --depth=250
git commit-graph write --reachable
```

### Avoiding unnecessary churn

* Use `export.HasChanges` / `export.WriteExportIfChanged` so unchanged records do not get rewritten solely for `wof:lastmodified` or formatting differences.
* When fixing encoding issues (for example with `wof repo fix-types`), leave `-export=false` unless you specifically need to re-export modified records.
* Group bulk updates into a single commit rather than thousands of single-file commits.
* Keep large derived artifacts (Parquet, SQLite, PMTiles) out of Git and distribute them separately.

---

## Possible approaches going forward: sidecar history archives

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
     git bundle create repo-archive-2027.bundle --all
     ```

3. **Create a new orphan root commit** containing the exact same tree as `CUTOFF`:

   ```sh
   NEW_ROOT=$(git commit-tree "$CUTOFF^{tree}" -m "Initial commit (history archived at $CUTOFF)")
   ```

   Record the cutoff SHA (and archive location) in the commit message or a small manifest file listing `{year, new_root, archive_tip, bundle_url}` so each epoch is easy to trace.

4. **Reset `main`, prune, and force-push**:

   ```sh
   git branch -f main "$NEW_ROOT"
   git checkout main
   git reflog expire --expire=now --all
   git gc --prune=now --aggressive
   git push --force origin main
   ```

   *(To keep a window of recent commits instead of starting flat, graft the first kept commit onto `NEW_ROOT` with `git replace --graft` and run `git filter-repo --force` before force-pushing.)*

### Updating an existing checkout after an archive event

* **Clean checkout**:
  ```sh
  git fetch --prune origin
  git checkout main
  git reset --hard origin/main
  git reflog expire --expire=now --all
  git gc --prune=now
  ```
* **Uncommitted local changes**:
  ```sh
  git stash push -u
  git fetch --prune origin
  git reset --hard origin/main
  git stash pop
  ```
* **Local commits on a branch**:
  ```sh
  git fetch --prune origin
  git rebase --onto origin/main <old-base> my-branch
  ```

### Reconnecting archived history locally on demand

Anyone who needs `git log` or `git blame` across archive boundaries can fetch the archive and stitch it back locally with `git replace --graft`:

```sh
git fetch /path/to/repo-archive-2027.bundle refs/tags/archive-2027
ARCHIVE_TIP=$(git rev-parse FETCH_HEAD)
NEW_ROOT=$(git rev-list --max-parents=0 origin/main)
git replace --graft "$NEW_ROOT" "$ARCHIVE_TIP"
```

This process is chainable across multiple yearly archives (`R2 -> C2`, `R1 -> C1`). To remove the local stitch later:

```sh
git replace -d "$NEW_ROOT"
```

### Tradeoffs to keep in mind

* **Rewrites commit SHAs**: existing links to old commits and open pull requests based on the old history break and need to be rebased or re-cloned.
* **Replacements stay local**: `git replace` writes to `refs/replace/*` and is not pushed by default, so normal clones remain small.
* **Keep archive tips referenced**: if you stitch history locally and want to keep it across `git gc`, tag `ARCHIVE_TIP` or keep the bundle on hand to re-fetch.
