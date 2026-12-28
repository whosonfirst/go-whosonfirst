# Validate, format or export a record

Run from the root of this checkout:

```sh
make cli-wof
```

These operations answer different questions. Run them separately on the record for Notre-Dame-de-Grâce (`1108955927`), a part of Montreal:

```sh
# Does it pass the WOF property checks?
./bin/wof validate /usr/local/data/whosonfirst-data-admin-ca/data/110/895/592/7/1108955927.geojson

# How would it look with standard WOF formatting?
./bin/wof fmt /usr/local/data/whosonfirst-data-admin-ca/data/110/895/592/7/1108955927.geojson > formatted.geojson

# What would the exporter prepare for storage?
./bin/wof export -stdout /usr/local/data/whosonfirst-data-admin-ca/data/110/895/592/7/1108955927.geojson > exported.geojson
```

`validate` prints nothing if the record passes. Many older records, including Montreal's (`101736545`), have `uuuu` as an EDTF date, which `validate` currently rejects.

**`wof export` overwrites the input by default.** Keep `-stdout` when previewing. Never redirect output to the file you're reading: the shell truncates it before the command runs.

Formatting alone doesn't count as an export change. If you need canonical formatting even when nothing else changed, use `wof fmt`. Exporting a new primary record without a `wof:id` can request an ID from the default Brooklyn Integers provider.

[Back to the cookbook](../README.md)
