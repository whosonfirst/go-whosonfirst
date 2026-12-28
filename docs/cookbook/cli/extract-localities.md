# Extract current localities for a map or spreadsheet

Run from the root of this checkout:

```sh
make cli-wof
```

The examples read a checkout of [whosonfirst-data-admin-ca](https://github.com/whosonfirst-data/whosonfirst-data-admin-ca) in `/usr/local/data/whosonfirst-data-admin-ca`. The default `repo://` iterator looks for `data/` under the directory you supply. Put outputs outside that directory.

```sh
./bin/wof emit -include-alt-geoms=false \
  -query 'properties.wof:placetype=^locality$' \
  -query 'properties.mz:is_current=^1$' \
  -featurecollection -out localities.geojson \
  /usr/local/data/whosonfirst-data-admin-ca
```

Open `localities.geojson` in a GIS. Each `-query` pairs a JSON path with a regular expression. The anchors require an exact match. By default **all** queries must match. This selection deliberately excludes records whose current status is missing or unknown.

For a spreadsheet, start with the Standard Places Result (SPR) columns and add a property from the original document:

```sh
./bin/wof emit -include-alt-geoms=false \
  -query 'properties.wof:placetype=^locality$' \
  -query 'properties.mz:is_current=^1$' \
  -format csv -csv-append-property source=properties.src:geom \
  -out localities.csv \
  /usr/local/data/whosonfirst-data-admin-ca
```

For a quick trial, read a single WOF file, such as Montreal's, with its original numeric filename:

```sh
./bin/wof emit -include-alt-geoms=false \
  -iterator-uri file:// \
  -featurecollection -out montreal.geojson \
  /usr/local/data/whosonfirst-data-admin-ca/data/101/736/545/101736545.geojson
```

For large analytical extracts, write Parquet instead:

```sh
./bin/wof emit -include-alt-geoms=false \
  -query 'properties.wof:placetype=^locality$' \
  -query 'properties.mz:is_current=^1$' \
  -format parquet -out localities.parquet \
  /usr/local/data/whosonfirst-data-admin-ca
```

[Back to the cookbook](../README.md)
