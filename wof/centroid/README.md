# wof

## wof centroid

Print the centroid of one or more records as CSV data. The centroid is read from the record's properties, using the first of the `lbl`, `reversegeo`, `mps` or `geom` coordinates which are present. The `source` column records which was used, and is `nullisland` if there are none.

To calculate a new label centroid from a record's geometry use [wof label-centroid](label).

```
$> ./bin/wof centroid -h
Emit centroids data (source, latitude, longitude) for one or more Who's On First records as CSV-encoded properties.
Usage:
	 ./bin/wof emit [options] path(N) path(N)
```

The `emit` in the usage line is an error in the help text; the command is `wof centroid`.

### Examples

From the root of a data repository:

```
$> ./bin/wof centroid 101736545
latitude,longitude,source,uri
45.572744,-73.586295,lbl,/usr/local/data/whosonfirst-data-admin-ca/data/101/736/545/101736545.geojson
```

See [paths and URIs](../../cmd/wof/README.md#paths-and-uris) for the values which can be passed as arguments.
