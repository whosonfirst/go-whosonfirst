# Point-in-polygon queries

Run from the root of this checkout. These commands query `spatial.db`, a SQLite index built as described in [Index records in a database](index-database.md).

```sh
make cli-wof
```

`wof pip` performs a point-in-polygon query for a `-latitude` / `-longitude` coordinate and emits JSON containing `wof:parent_id`, `wof:hierarchy`, and `wof:country`:

```sh
./bin/wof pip \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  -latitude 37.62113 \
  -longitude -122.3842922
```

Use `wof repip` to resolve hierarchies for existing records. By default it prints changed records to standard output and leaves the input files untouched:

```sh
./bin/wof repip \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  /path/to/record.geojson
```

To **update files in place**, pass `-stdout=false`:

```sh
./bin/wof repip \
  -stdout=false \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  /path/to/record.geojson
```

Both `wof pip` and `wof repip` accept `-strategy`. The default, `whosonfirst://`, can merge multiple candidate hierarchies. Use `first://`, `forgiving://` or `single://` to select a single candidate instead. See [hierarchy strategies](../../SPATIAL.md#strategies) for how each handles missing or ambiguous parents.

[Back to the cookbook](../README.md)
