# Find a place's ancestors and successors

Run from the root of this checkout:

```sh
make cli-wof
```

Edmonton International Airport (`102554473`) illustrates why looking at `wof:parent_id` alone can be misleading:

```sh
./bin/wof property -prefix properties \
  -path wof:parent_id -path wof:hierarchy.0.county_id \
  -path wof:hierarchy.0.country_id \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/473/102554473.geojson
# -1
# 1158863201
# 85633041
```

The direct parent is unknown (`-1`), but the hierarchy still identifies a county and country. The `.0` selects the first hierarchy. A place can have more than one, so use `-path wof:hierarchy` to inspect them all.

Check status separately from succession:

```sh
./bin/wof property -prefix properties \
  -path mz:is_current -path edtf:cessation -path wof:superseded_by \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/473/102554473.geojson
```

`mz:is_current` uses `1` for current, `0` for not current and `-1` for unknown. A place can cease to exist without a successor. Don't discard historical records just because they aren't suitable for a present-day map.

[Back to the cookbook](../README.md)
