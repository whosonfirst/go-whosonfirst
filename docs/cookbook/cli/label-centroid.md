# Calculate a label point for a map

San Francisco's boundary includes the Farallon Islands. The geometric centroid of the whole record falls in the Pacific Ocean. For a map label, `wof label-centroid` uses the largest polygon so the label lands over the city instead.

Run from the root of this checkout:

```sh
make cli-wof
wof=./bin/wof
record=spr/fixtures/85922583.geojson
```

Calculate a label point from the feature's geometry and print it as CSV:

```sh
"$wof" label-centroid "$record"
# latitude,longitude,source,uri
# 37.77534558105468,-122.43960904785156,label-centroid,spr/fixtures/85922583.geojson
```

To add the label as a separate layer on a map, use `-geojson` to write a new GeoJSON Point feature. Pass `-` in place of the file path to read a single feature from STDIN:

```sh
"$wof" label-centroid -geojson - < "$record" > san-francisco-label.geojson
```

The Point feature includes `lbl:latitude` and `lbl:longitude` properties that match its coordinates. The original record is unchanged. To read its stored centroid instead of calculating a new one, use `wof centroid`:

```sh
"$wof" centroid "$record"
```

[Back to the cookbook](../README.md)
