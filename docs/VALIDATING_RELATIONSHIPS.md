# Validating relationships across Who's On First documents

`wof validate` examines individual documents. `wof experimental validate-relationships` compares documents. A record can be valid GeoJSON, have a valid ID and still list a parent that points back to it. Detecting that cycle requires seeing both records.

**Experimental commands may change without notice. Backwards compatibility between releases is not guaranteed.** The relationship validator is read-only by default.

## Choose the evidence

```sh
$> wof experimental validate-relationships ./administrative-places ./venues

$> wof experimental validate-relationships -iterator-uri parquet:// \
    -format csv ./whosonfirst-data-admin-ca.parquet > findings.csv
```

Pass flags first. The default `-iterator-uri repo://` expects repository roots, not their `data/` directories. All arguments use the same iterator. Supply the parents and successors you want to check in the same run as their children and predecessors. A reference outside that selection is unresolved, not necessarily wrong.

The validator loads principal features through `graph.Load`. It skips alternate geometries and editor backups ending in `~`. It retains relationship declarations, source paths and duplicate documents in memory, not a copy of every geometry. Invalid input that cannot be decoded by the graph loader stops the run. This is not a replacement for document validation.

A canonical database may return only one representative per ID. That is useful for queries but can hide competing declarations and does not identify the exact bytes to edit. This command checks iterator sources, not a `graph.Database`. Memory requirements grow with the number of documents and relationships.

## Read the report

Every format reports the same fields, even when a flag is false or a string is empty:

`check,severity,controlled,id,repo,placetype,message,repairable,source,path`

`repo` is the declared `wof:repo`. `source` is the supplied iterator input and `path` locates the document within it. These distinguish copies of one ID. `-format text` writes one line of `key=value` pairs per finding, quoting empty strings and values containing spaces. `-format json` writes an array of objects with numeric IDs and Boolean flags. `-format csv` writes the header above and one row per finding.

The summary goes to standard error in every format, alongside progress and proposed edits. It counts all principal documents and only the findings selected for output, grouped by severity and check. A completed report with errors produces a nonzero exit status, as do loading or writing failures. Warnings alone do not. Inspect standard error to distinguish a failed run from reported data errors.

`-check` selects one check for reporting, exit status and repairs. It does not discard evidence from other checks. For instance, `-check hierarchy_stale` cannot make a duplicate record safe to edit. Run `-h` to see the checks available for the active policy.

| Check | What it means |
| --- | --- |
| `duplicate_id` | Multiple documents declare the same `wof:id`. Matching relationship declarations from different sources and declared repositories give a warning; other duplicates are errors. No duplicate is editable. |
| `id_mismatch` | A supplied top-level feature ID or local repository filename disagrees with `wof:id`. |
| `missing_parent` | The nonnegative `wof:parent_id` is absent from the selection. Zero is Earth. Negative sentinel values do not create edges. |
| `parent_cycle` | Following parent IDs returns to the starting record. |
| `hierarchy_parent_mismatch` | None of the populated child hierarchies mentions the direct parent. |
| `hierarchy_stale` | No single hierarchy of the parent is contained in the child entry. Extra child keys are allowed. The closest branch is shown for diagnosis, not automatically selected for repair. |
| `hierarchy_role_collision` | The closest differences only involve roles identifying the child itself. Replacing these values would erase its identity. |
| `placetype_unknown` | A nonempty placetype is absent from the selected specification. |
| `placetype_invalid` | The known parent type is not an allowed ancestor of the known child type. This is an ancestry check, not an immediate-parent-only check. |
| `supersedes_missing` | A named predecessor or successor is outside the selection. |
| `supersedes_asymmetric` | Both ends are loaded but only one declares the transition. The tool cannot infer which end is wrong. |
| `supersedes_cycle` | A chronological chain returns to its starting record. Reciprocal declarations of one transition describe the same direction. |
| `is_current_inconsistent` | A current record (`mz:is_current = 1`) declares deprecation or names a successor. Unknown status (`-1`) is valid and neither treated as current nor inactive. |
| `active_child_inactive_parent` | A current, non-deprecated child has an inactive or deprecated parent. This is a warning by default. |

## Applying corrections

**Important: Only unfiltered local repository checkouts (`repo://`) are writable at this time.** Parameterized `repo://?...` URIs still run filename `id_mismatch` checks, but writes are blocked because query filters can hide duplicates, competing successors, or cycles.

```sh
# Preview only: no files are opened for writing.
$> wof experimental validate-relationships -check hierarchy_stale -fix ./repo

# Write the selected corrections after reviewing the preview.
$> wof experimental validate-relationships -check hierarchy_stale -fix -dry-run=false ./repo
```

`repairable` means the evidence supports a known correction. `controlled` means `wof:controlled` protects a property involved in it. A finding can be both. `-fix-controlled` includes eligible protected changes without removing the declaration. It applies to every selected record, so preview again with the same flags before writing. It never bypasses identity, cycle or ambiguity checks. Without `-fix` neither `-fix-controlled` nor `-dry-run=false` changes files.

* **Hierarchy:** Only fill missing keys. For a parent with two county branches, a child naming one county can inherit a missing key from that branch. A child naming neither cannot choose between different additions. All compatible branches must imply exactly the same additions. For a child with multiple locations, the selected entry must already name the direct parent. Never replace existing values, copy the child's ID as an ancestor or invent a branch. The generic command leaves `wof:belongsto` alone: explicit membership is a separate declaration.
* **Status:** Only change numeric `mz:is_current` from `1` to `0`. Require either a complete deprecation date no later than today in UTC, or, in the absence of deprecation, exactly one loaded, non-deprecated, reciprocal successor with no competing claim. Cessation alone is insufficient.

A target and its supporting parent or successor must have consistent identities, matching top-level IDs and no detected cycles. The validator checks the loaded content against disk, patches only planned properties and replaces each regular file by renaming a temporary file in the same directory. It does not perform a full export or update `wof:lastmodified`. Keep the checkout clean and avoid concurrent writers. Multiple files are **not** one transaction: earlier changes remain if a later write fails.

A preview reports the original data. A successful write triggers one fresh validation, not repeated repair passes. Review the diff and remaining findings before another run. A missing ancestor can reflect a historical boundary or an intentional omission, even when there is only one mechanical way to fill it.

## Use the Go library

Import `github.com/whosonfirst/go-whosonfirst/v5/x/validate/relationships`. `Validate` and `PlanFixes` do not write. For example, inside a function returning `error`:

```go
opts := relationships.Options{}
result, err := relationships.Validate(ctx, "repo://", sources, opts)

if err != nil {
    return fmt.Errorf("Failed to validate sources, %w", err)
}

findings := result.Report("hierarchy_stale")
for _, finding := range findings {
    fmt.Println(finding.Source, finding.Path, finding.Message)
}

include_controlled := false
plan := result.PlanFixes("hierarchy_stale", include_controlled)
for _, correction := range plan {
    id, repo, source, path := correction.Target()
    changes := correction.Changes()
    reasons := correction.Reasons()
    fmt.Println(id, repo, source, path, changes, reasons)
}
return nil
```

An empty check selects all findings or eligible corrections. Use `opts.Checks()` to validate a user-supplied name. `relationships.Apply(ctx, plan)` accepts the reviewed plan or a subset and returns the number written and any error. Reload with `Validate` after applying. The shared `app/validate/relationships` launcher handles flags, reports, previews and revalidation. Its `RunWithOptions` returns `ErrFindings` when a completed report contains errors.

### Local policy without changing the graph

The zero value of `Options` uses the core `wof:placetype` specification. Set `PlacetypeProperty` to a property relative to `properties` and `Specification` to a combined [custom and core specification](PLACETYPES.md#placetype-concordances). No fallback to another record property is implied. `ConcordancesDisabled` tests literal ancestry. `ConcordancesWithCorePlacetype` allows one-step substitutions when either endpoint is core. `ConcordancesAlways` also permits them between custom types. Both opt-in policies require `ConcordanceNamespace`.

Set `InactiveParentIsError` to treat inactive parents as errors. Set `UpdateBelongsTo` only if newly inherited, nonnegative ancestor IDs must also be appended to explicit membership. Existing membership values and order are preserved. If an addition would touch a controlled membership list, its hierarchy edit requires authorization too.

Branching supersession is legitimate. There is no default rule that records sharing an external ID must form a single history. A caller that tracks phases of the same entity can opt in by placetype:

```go
opts.Lineages = map[string]relationships.LineageRule{
    "venue": {
        IdentityProperty: "catalog:place_id",
        SingleHead:       true,
        SingleTail:       true,
        RequireConnected: true,
    },
}
```

Groups include non-deprecated records of the selected type with the same nonempty string or numeric identifier. `PositiveInteger` restricts IDs to positive integers and normalizes decimal strings. Otherwise string IDs such as `001` and `1` remain distinct. `SingleHead` reports `lineage_multiple_heads` for multiple records without predecessors. `SingleTail` reports `lineage_multiple_tails` for multiple records without successors. `RequireConnected` reports `lineage_disconnected` when the group cannot be traversed using links in either direction. These are review findings, not authority to add links.
