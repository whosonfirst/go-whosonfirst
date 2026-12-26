# Run the Spelunker from a Parquet distribution

The [Spelunker](../../SPELUNKER.md) does not query Parquet files directly, but the files produced by `wof dist parquet` can be used to build its database. Run from the root of this checkout.

```sh
make cli-wof
make cli-spelunker

mkdir -p dist

./bin/wof dist parquet \
  -iterator-uri file:// \
  -bucket-uri dist \
  export/fixtures/no-changes.geojson

./bin/wof index sql \
  -spelunker-tables \
  -database-uri 'sql://sqlite?dsn=spelunker.db' \
  -iterator-uri parquet:// \
  dist/no-changes.geojson.parquet

./bin/wof-spelunker-httpd \
  -spelunker-uri 'sql://sqlite?dsn=spelunker.db'
```

Then open <http://localhost:8080/id/39312189>.

`wof dist parquet` writes a file for each source, named after that source, and a `whosonfirst-data-{placetype}.parquet` file for each placetype. Index the source files: a placetype file only contains records of that placetype. See [the distribution documentation](../../../wof/dist/README.md) for other sources and destinations.

[Back to the cookbook](../README.md)
