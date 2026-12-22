# Extract current localities for a map or spreadsheet

Run from the root of this checkout:

```sh
make cli-wof
wof=./bin/wof
```

Set `repo` to a local checkout of [whosonfirst-data-admin-us](https://github.com/whosonfirst-data/whosonfirst-data-admin-us). The default `repo://` iterator looks for `data/` under the directory you supply. Put outputs outside that directory.

```sh
repo=/path/to/whosonfirst-data-admin-us

"$wof" emit -include-alt-geoms=false \
  -query 'properties.wof:placetype=^locality$' \
  -query 'properties.mz:is_current=^1$' \
  -featurecollection -out localities.geojson "$repo"
```

Open `localities.geojson` in a GIS. Each `-query` pairs a JSON path with a regular expression. The anchors require an exact match. By default **all** queries must match. This selection deliberately excludes records whose current status is missing or unknown.

For a spreadsheet, start with the Standard Places Result (SPR) columns and add a property from the original document:

```sh
"$wof" emit -include-alt-geoms=false \
  -query 'properties.wof:placetype=^locality$' \
  -query 'properties.mz:is_current=^1$' \
  -format csv -csv-append-property source=properties.src:geom \
  -out localities.csv "$repo"
```

For a quick trial, replace `"$repo"` with `-iterator-uri file:// "$file"` where `file` is a WOF file with its original numeric filename. For large analytical extracts, use `-format parquet -out localities.parquet` instead of the CSV options. See the [CLI cookbook](../../../app/wof/COOKBOOK.md) for multi-repository GeoParquet examples.

[Back to the cookbook](../README.md)
