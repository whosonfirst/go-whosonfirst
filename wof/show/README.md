# wof

## wof show

Show one or more records on a map in your web browser. Feature popups always include `wof:id`, `wof:name`, `wof:placetype`, `mz:is_current` and `src:geom`; use `-label` to add more properties.

```
$> ./bin/wof show -h
Command-line tool for serving GeoJSON features from an on-demand web server.
Usage:
	 ./bin/wof path(N) path(N)
Valid options are:
  -browser-uri string
    	A valid sfomuseum/go-www-show/v2.Browser URI. Valid options are: web:// (default "web://")
  -cluster-markers
    	Cluster markers that a proximate to one another.
  -esri-feature-layer value
    	One or more ESRI Feature layer URIs to use as a base map. Required if -map-provider is 'esri'.
  -featurecollection
    	Boolean flag indicating input data is a GeoJSON FeatureCollection.
  -label value
    	Zero or more (GeoJSON Feature) properties to use to construct a label for a feature's popup menu when it is clicked on.
  -map-provider string
    	Valid options are: leaflet, protomaps, esri. (default "leaflet")
  -map-tile-uri string
    	A valid Leaflet tile layer URI. See documentation for special-case (interpolated tile) URIs. (default "https://tile.openstreetmap.org/{z}/{x}/{y}.png")
  -pane value
    	Zero or more {LABEL}={Z_INDEX} pairs used to define Leaflet pane information.
  -point-style string
    	A custom Leaflet style definition for point geometries. This may either be a JSON-encoded string or a path on disk.
  -port int
    	The port number to listen for requests on (on localhost). If 0 then a random port number will be chosen.
  -protomaps-max-data-zoom int
    	The maximum zoom (tile) level for data in a PMTiles database. Necessary for "over-zooming".
  -protomaps-theme string
    	A valid Protomaps theme label. (default "white")
  -style string
    	A custom Leaflet style definition for geometries. This may either be a JSON-encoded string or a path on disk.
  -verbose
    	Enable verbose (debug) logging.

If the only path as input is "-" then data will be read from STDIN.
```

### Examples

For example:

```
$> ./bin/wof show montreal.geojson 
Records are viewable at http://localhost:63675
```

This should automatically open a new window in your default browser like this:

![](../../app/wof/docs/images/wof-show-montreal.png)

As of this writing there is minimal styling and little to no interactivity. That may (or may not) change. Right now this tool is principally just to be able to look at one or more Who's On First features on a map.
