# Find the parent of a point and update a hierarchy

Run from the root of this checkout:

```sh
make cli-wof
wof=./bin/wof
repo=/path/to/whosonfirst-data-admin-us
```

Start with an administrative data repository covering the point. Build a local SQLite index once, then reuse it for queries:

```sh
"$wof" index sql -spatial-tables \
  -database-uri 'sql://sqlite?dsn=spatial.db' "$repo"

"$wof" pip -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  -latitude 37.62113 -longitude -122.3842922 -placetype venue
```

The two URIs address the same file. `sql://` selects the SQL indexer connection; `sqlite://` selects the spatial query backend. The coordinates are near San Francisco International Airport. `-placetype venue` describes the point, **not** the type of parent to return. The result is a proposed parent, hierarchy and country, not every polygon containing the point.

To use an existing feature's geometry instead, preview a record covered by the index:

```sh
place=/path/to/venue.geojson
"$wof" repip -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' "$place"
```

`repip` prints only changed records. No output after a successful run means there was nothing to write. Check the proposed hierarchy before updating the file, especially near a boundary or if the index lacks local coverage. To apply the result in place and run the exporter:

```sh
"$wof" repip -stdout=false -export \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' "$place"
```

The default `whosonfirst://` strategy can merge hierarchies and retain a more distant ancestor without making it the direct parent. Use `-strategy single://` if your workflow should fail unless exactly one candidate is found. See [hierarchy resolution](../../../spatial/hierarchy/README.md) for custom strategies and [the indexing guide](../../../database/README.md#table-presets) for other table presets.

[Back to the cookbook](../README.md)
