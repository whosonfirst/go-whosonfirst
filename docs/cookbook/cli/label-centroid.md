# Calculate a label point for a map

Montreal's boundary is a MultiPolygon made of several separate parts. For a map label, `wof label-centroid` uses the largest polygon, so that outlying parts don't pull the label away from the main one.

Run from the root of this checkout:

```sh
make cli-wof
```

Calculate a label point from the feature's geometry and print it as CSV:

```sh
./bin/wof label-centroid /usr/local/data/whosonfirst-data-admin-ca/data/101/736/545/101736545.geojson
# latitude,longitude,source,uri
# 45.57300592919923,-73.59553249658202,label-centroid,/usr/local/data/whosonfirst-data-admin-ca/data/101/736/545/101736545.geojson
```

To add the label as a separate layer on a map, use `-geojson` to write a new GeoJSON Point feature. Pass `-` in place of the file path to read a single feature from STDIN:

```sh
./bin/wof label-centroid -geojson - < /usr/local/data/whosonfirst-data-admin-ca/data/101/736/545/101736545.geojson > montreal-label.geojson
```

The Point feature includes `lbl:latitude` and `lbl:longitude` properties that match its coordinates. The original record is unchanged. To read its stored centroid instead of calculating a new one, use `wof centroid`:

```sh
./bin/wof centroid /usr/local/data/whosonfirst-data-admin-ca/data/101/736/545/101736545.geojson
```

[Back to the cookbook](../README.md)
