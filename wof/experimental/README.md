# wof experimental

**Experimental commands may change without notice. There are no guarantees of backwards compatibility between releases.** Check the help for the version you are running before relying on a command in a script.

```text
Usage: wof experimental [CMD] [OPTIONS]
Experimental commands may change without notice. Backwards compatibility between releases is not guaranteed.
Valid commands are: graph, validate-relationships
```

Use `wof experimental -h` to list commands. Builds with the `no_experimental` tag omit this group.

## wof experimental graph

Explore direct parents, children, predecessors and successors in a local web browser. Enter a Who's On First ID or click a node to center the graph on that record. The hop controls change how far to follow declarations. The viewer also follows parent chains to connect the visible records. **Show children** uses `wof:parent_id`, not every mention in a hierarchy. Large groups appear as a paginated list rather than nodes.

```text
$ wof experimental graph -h
Experimental commands may change without notice. Backwards compatibility between releases is not guaranteed.
Explore Who's On First parent and supersession relationships in a browser.
Usage: wof experimental graph [options] (source [source...] | -database-uri URI)
  -browser-uri string
        Browser URI for the local viewer. (default "web://")
  -database-uri string
        An existing graph database, e.g. sql://sqlite?dsn=graph.db.
  -host string
        Hostname for the local web server. (default "localhost")
  -id int
        Positive Who's On First ID to open instead of the index.
  -iterator-uri string
        A WOF iterator URI (default repo://).
  -max-child-nodes int
        Maximum children drawn as nodes before switching to a list (0 uses 10).
  -placetype-property string
        Preferred placetype property (falls back to wof:placetype).
  -port int
        Port for the local web server (0 chooses an available port).
```

The browser fetches `/id/{id}/geojson` once to populate both the map and the properties sidebar. **Raw GeoJSON** opens the same complete feature, including the original coordinates.

### Examples

Place flags before sources. To load one or more local repositories into memory:

```sh
wof experimental graph ./whosonfirst-data-admin-ca ./whosonfirst-data-admin-us
```

The index lists records without a resolvable direct parent in the selection. **Reload graph** rereads those sources. A missing parent may simply be outside the selection.

To open a record from a Parquet file:

```sh
wof experimental graph -iterator-uri parquet:// -id 1108955767 \
    ./whosonfirst-data-admin-ca.parquet
```

Non-`repo://` iterator modes (such as `parquet://`, `git://`, or `geojsonl://`) keep every principal GeoJSON body in memory until the viewer closes, and reloading briefly holds both the old and new snapshots. `repo://` reads requested features from disk on demand. For large non-`repo://` sources, building a SQLite database with `-graph-tables` is the remedy so features and relationships are queried on demand:

```sh
wof index sql -graph-tables -database-uri 'sql://sqlite?dsn=canada.db' \
    -iterator-uri parquet:// ./whosonfirst-data-admin-ca.parquet
wof experimental graph -database-uri 'sql://sqlite?dsn=canada.db' -id 1108955767
```

Do not combine `-database-uri` with source paths or `-iterator-uri`. Database mode starts with ID lookup unless `-id` is supplied. It does not enumerate roots or rebuild the index. Stop the server with Control-C.

## wof experimental validate-relationships

Check parentage, hierarchy, placetypes, supersession, identity and current status across iterator sources. Pass related sources together. Missing references are warnings because the selection may be incomplete.

```sh
wof experimental validate-relationships -h
wof experimental validate-relationships -format csv ./repo-a ./repo-b
wof experimental validate-relationships -iterator-uri parquet:// \
    -check hierarchy_stale ./whosonfirst-data-admin-ca.parquet
wof experimental validate-relationships -fix -check is_current_inconsistent ./repo-a ./repo-b
```

The last example previews changes. Only `-fix -dry-run=false` writes files, and only for an unfiltered `repo://` URI. Parameterized `repo://?...` URIs are still local for filename `id_mismatch` checks, but writes are blocked because filters can hide competing evidence. Read [Relationship validation](../../docs/VALIDATING_RELATIONSHIPS.md) before enabling writes or overriding `wof:controlled`.
