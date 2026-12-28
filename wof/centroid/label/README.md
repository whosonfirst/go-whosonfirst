# wof

## wof label-centroid

Calculate a label centroid, a point inside the geometry, from the geometry of a GeoJSON Feature. This does not update the record. To read the centroid already stored in a record's properties use [wof centroid](..).

```
$> ./bin/wof label-centroid -h
Calculate a label centroid from the geometry of a GeoJSON feature. Use - to read from STDIN.
Usage:
	 ./bin/wof label-centroid [options] path
  -geojson
    	Emit the label centroid as a GeoJSON Point feature instead of CSV.
```

The command accepts a single file path, or `-` for STDIN. Unlike most `wof` commands, IDs and `repo://` URIs are not expanded.

### Examples

```
$> ./bin/wof label-centroid 101736545.geojson
latitude,longitude,source,uri
45.573005901654156,-73.59553212230543,label-centroid,101736545.geojson
```

With `-geojson` the coordinates are rounded to six decimal places:

```
$> cat 101736545.geojson | ./bin/wof label-centroid -geojson -
{"type":"Feature","geometry":{"type":"Point","coordinates":[-73.595532,45.573006]},"properties":{"lbl:latitude":45.573006,"lbl:longitude":-73.595532}}
```
