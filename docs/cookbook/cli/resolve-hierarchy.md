# Find the parent of a point and update a hierarchy

Run from the root of this checkout:

```sh
make cli-wof
```

Start with an administrative data repository covering the point. The examples use a checkout of [whosonfirst-data-admin-ca](https://github.com/whosonfirst-data/whosonfirst-data-admin-ca) in `/usr/local/data/whosonfirst-data-admin-ca`. Build a local SQLite index once, then reuse it for queries:

```sh
./bin/wof index sql -spatial-tables \
  -database-uri 'sql://sqlite?dsn=spatial.db' \
  /usr/local/data/whosonfirst-data-admin-ca

./bin/wof pip -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  -latitude 45.467368 -longitude -73.743634 -placetype venue
```

The two URIs address the same file. `sql://` selects the SQL indexer connection; `sqlite://` selects the spatial query backend. The coordinates are at Montreal-Trudeau Airport. `-placetype venue` describes the point, **not** the type of parent to return. The result is a proposed parent, hierarchy and country, not every polygon containing the point.

To use an existing feature's geometry instead, preview a record covered by the index:

```sh
./bin/wof repip -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

`repip` prints only changed records. No output after a successful run means there was nothing to write. Check the proposed hierarchy before updating the file, especially near a boundary or if the index lacks local coverage. To apply the result in place and run the exporter:

```sh
./bin/wof repip -stdout=false -export \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

The default `whosonfirst://` strategy can merge hierarchies and retain a more distant ancestor without making it the direct parent. Use `-strategy single://` if your workflow should fail unless exactly one candidate is found. See [hierarchy resolution](../../SPATIAL.md#hierarchy-resolvers) for custom strategies and [the indexing guide](../../DATABASES.md#table-presets) for other table presets.

[Back to the cookbook](../README.md)
