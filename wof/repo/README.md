## wof repo

Operates on Who's On First repositories.

```
$> wof repo -h
Usage: wof repo [CMD] [OPTIONS]
Valid commands are: ensure-data, fix-types, migrate, re-export
```

### wof repo ensure-data

Ensures each repository contains a `data/` directory and creates a placeholder file (default `.gitkeep`) when it is empty so Git tracks the directory.

```sh
# Ensure the current directory has data/
wof repo ensure-data

# Ensure multiple repositories, removing stale .gitkeep files when populated
wof repo ensure-data -remove-placeholder /path/to/repo-a /path/to/repo-b
```

At the end of a run, `wof repo ensure-data` logs the number of checked repositories and each unique repository path that was updated.

### wof repo fix-types

Scans records using `gjson.GetManyBytes` (without parsing geometry) and fixes JSON type encoding issues such as string-encoded IDs (`"85669283"` -> `85669283`).

```sh
# Dry-run scan
wof repo fix-types /path/to/repo

# Fix in place across a single repo without re-exporting
wof repo fix-types -fix-ids -writer-uri repo:///path/to/repo /path/to/repo

# Fix in place across multiple repos using the {source} template
# Writers are created lazily only for repos that contain a record needing fixes
wof repo fix-types \
  -fix-ids \
  -writer-uri 'repo://{source}' \
  /usr/local/data/whosonfirst-data/whosonfirst-data-postalcode-*

# Check custom integer and float paths alongside the standard ID fields
wof repo fix-types \
  -fix-ids \
  -float-path properties.geom:latitude \
  -writer-uri 'repo://{source}' \
  /path/to/repo
```

At the end of a run, `wof repo fix-types` logs the unique sorted iterator sources for which at least one fix was applied. In Go, add new type fixers by implementing `PropertyFixer` and passing custom `[]TypeRule` entries in `FixTypesOptions.Rules`.

### wof repo migrate

Copies matching records from a local source `repo://` repository to a local target `repo://` repository, updates `wof:repo` to the target repository name, appends the previous `wof:repo` to `wof:repo_previous`, and removes each migrated file from the source repository only after the target write succeeds.

`-dry-run` defaults to `true`. Pass `-dry-run=false` to write to the target and remove files from the source. Both repository paths must already exist and be directories.

Pass `-deprecated` to migrate only records where `properties.edtf:deprecated` is present (equivalent to `-query 'properties.edtf:deprecated=.*'`).

```sh
# Preview migrating matching venue records
wof repo migrate \
  -query 'properties.wof:placetype=venue' \
  /path/to/source-repo /path/to/target-repo

# Apply the migration
wof repo migrate \
  -dry-run=false \
  -query 'properties.wof:placetype=venue' \
  /path/to/source-repo /path/to/target-repo
```

### wof repo re-export

Re-exports every record yielded by an iterator using a Who's On First exporter.

```sh
wof repo re-export \
  -iterator-uri repo:// \
  -writer-uri repo:///path/to/repo \
  /path/to/repo
```

By default, alternate geometry records are skipped (`-skip-alt=true`) and records are only written when export produces changes (`-only-if-changed=true`).
