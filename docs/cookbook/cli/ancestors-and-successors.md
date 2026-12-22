# Find a place's ancestors and successors

Run from the root of this checkout:

```sh
make cli-wof
wof=./bin/wof
record=export/fixtures/no-changes.geojson
```

The postal code illustrates why looking at `wof:parent_id` alone can be misleading:

```sh
"$wof" property -prefix properties \
  -path wof:parent_id -path wof:hierarchy.0.locality_id \
  -path wof:hierarchy.0.country_id "$record"
# -1
# 1126001183
# 85633159
```

The direct parent is unknown (`-1`), but the hierarchy still identifies a locality and country. The `.0` selects the first hierarchy. A place can have more than one, so use `-path wof:hierarchy` to inspect them all.

Check status separately from succession:

```sh
"$wof" property -prefix properties \
  -path mz:is_current -path edtf:cessation -path wof:superseded_by "$record"
```

`mz:is_current` uses `1` for current, `0` for not current and `-1` for unknown. A place can cease to exist without a successor. Don't discard historical records just because they aren't suitable for a present-day map.

[Back to the cookbook](../README.md)
