# Propagate a parent record across repositories

Use [`wof parent propagate`](../../../wof/parent/README.md) to copy `wof:parent_id`, `wof:hierarchy`, `wof:country`, and optionally `geometry` and `wof:controlled` from a parent record in one repository to matching records in another repository, and then continue propagating updates down to their descendants in other repositories.

## Example

```sh
/usr/local/whosonfirst/go-whosonfirst/bin/wof parent propagate \
  -query properties.wof:repo=sfomuseum-data-collection \
  -parent-id 1159162825 \
  -parent-reader repo:///usr/local/data/sfomuseum-data-architecture \
  -iterator-uri 'repo://?exclude=properties.edtf:deprecated=.*' \
  -writer-uri sfomuseum-data-collection=repo:///usr/local/data/sfomuseum-data-collection \
  -writer-uri sfomuseum-data-media-collection=repo:///usr/local/data/sfomuseum-data-media-collection \
  -writer-uri sfomuseum-data-media=repo:///usr/local/data/sfomuseum-data-media \
  -geometry \
  -descendant-geometry \
  -controlled \
  -descendant-controlled \
  /usr/local/data/sfomuseum-data-*
```

## How the moving pieces fit together

| Part | Role |
| --- | --- |
| `-parent-id 1159162825` | The ID of the parent record whose properties (and optional geometry / `wof:controlled`) are propagated. |
| `-parent-reader repo:///usr/local/data/sfomuseum-data-architecture` | Where to load the parent record from (Repo A). This is separate from the iterator sources being updated. |
| `-iterator-uri 'repo://?exclude=properties.edtf:deprecated=.*'` | Walks each source repository's `data/` directory and excludes deprecated records from **both** Wave 0 and descendant waves (Waves 1..N). |
| `-query properties.wof:repo=sfomuseum-data-collection` | Selects which records are **Wave 0 targets** (Repo B). Only Wave 0 targets have their `wof:parent_id` set to `1159162825`. Without this filter, Wave 0 would also overwrite `wof:parent_id` on records in `sfomuseum-data-media-collection` and `sfomuseum-data-media` instead of leaving them parented by their existing records. |
| `-writer-uri <repo>=<URI>` | Routes each updated record to the right local writer based on its `wof:repo` property. Because all three repositories live under `/usr/local/data/` and their directory names match `wof:repo`, this can also be written as `-writer-uri 'repo:///usr/local/data/{repo}'`. Multi-repo routing assumes local-only writers for now. |
| `-geometry` | Copies the parent record's `geometry` onto Wave 0 targets (`sfomuseum-data-collection`). |
| `-descendant-geometry` | Also copies the parent record's `geometry` onto descendants in Waves 1..N (`sfomuseum-data-media-collection`, `sfomuseum-data-media`). **Warning:** this overwrites each descendant's own shape. |
| `-controlled` | Copies the parent record's `wof:controlled` list onto Wave 0 targets. |
| `-descendant-controlled` | Also copies the parent record's `wof:controlled` list onto descendants in Waves 1..N. |
| `/usr/local/data/sfomuseum-data-*` | Positional iterator sources passed to both Wave 0 and Waves 1..N. Descendants are discovered automatically using `travel/traveler.BelongsToTraveler` (matching `wof:belongsto`, `wof:parent_id`, and `wof:hierarchy`). |

## What happens step by step

1. **Load parent**: reads record `1159162825` once from `sfomuseum-data-architecture`.
2. **Wave 0 (direct targets)**: iterates `/usr/local/data/sfomuseum-data-*` (skipping deprecated and alternate files), keeps only records matching `properties.wof:repo=sfomuseum-data-collection`, sets `wof:parent_id`, `wof:hierarchy`, `wof:country`, `geometry`, and `wof:controlled`, exports, and writes each changed record via the `sfomuseum-data-collection` writer.
3. **Waves 1..N (descendants)**: starting from the IDs updated in the previous wave, uses `BelongsToTraveler` across `/usr/local/data/sfomuseum-data-*` to find child and grandchild records (for example in `sfomuseum-data-media-collection` and `sfomuseum-data-media`). Each descendant keeps its own `wof:parent_id`, inherits the updated `wof:hierarchy` and `wof:country` (plus `geometry` and `wof:controlled` because `-descendant-geometry` and `-descendant-controlled` are set), and is written to its own repository writer.

## Things to watch out for

* **Missing `-query`**: omitting `-query` causes Wave 0 to rewrite `wof:parent_id` on every record in every source repository to `-parent-id`.
* **Overwriting shapes**: only pass `-descendant-geometry` when descendants are genuinely supposed to share the parent's geometry.
* **Filtering descendants**: if you add `-descendant-query`, remember that skipping an intermediate descendant also stops propagation to any children beneath it that only reference it.
* **Typo check on `-writer-uri`**: every `repo=URI` value must match the record's exact `wof:repo` name and point to a valid local path.

See also: [Change a record's parent and hierarchy](reparent-record.md) and [Traveling](../../TRAVELING.md).
