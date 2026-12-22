# Validate, format or export a record

Run from the root of this checkout:

```sh
make cli-wof
wof=./bin/wof
record=export/fixtures/no-changes.geojson
```

These operations answer different questions. Run them separately on the sample record:

```sh
# Does it pass the WOF property checks?
"$wof" validate "$record"

# How would it look with standard WOF formatting?
"$wof" fmt "$record" > formatted.geojson

# What would the exporter prepare for storage?
"$wof" export -stdout "$record" > exported.geojson
```

**`wof export` overwrites the input by default.** Keep `-stdout` when previewing. Never redirect output to the file you're reading: the shell truncates it before the command runs.

Formatting alone doesn't count as an export change. If you need canonical formatting even when nothing else changed, use `wof fmt`. Exporting a new primary record without a `wof:id` can request an ID from the default Brooklyn Integers provider.

[Back to the cookbook](../README.md)
