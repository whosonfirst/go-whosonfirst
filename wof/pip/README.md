# wof

## wof pip

Perform a point-in-polygon operation for a coordinate and print the resulting `wof:parent_id`, `wof:hierarchy` and `wof:country` values as JSON. To update records instead use [wof repip](../repip).

```
$> ./bin/wof pip -h
Perform a point-in-polygon operation for a latitude/longitude coordinate and emit wof:parent_id, wof:hierarchy, and wof:country as JSON.
Usage:
	 ./bin/wof pip [options]
  -is-ceased value
    	One or more existential flags (-1, 0, 1) to filter results by.
  -is-current value
    	One or more existential flags (-1, 0, 1) to filter results by. If not set, records which are not current are excluded.
  -is-deprecated value
    	One or more existential flags (-1, 0, 1) to filter results by. If not set, deprecated records are excluded.
  -is-superseded value
    	One or more existential flags (-1, 0, 1) to filter results by. If not set, superseded records are excluded.
  -is-superseding value
    	One or more existential flags (-1, 0, 1) to filter results by.
  -latitude float
    	A valid latitude.
  -longitude float
    	A valid longitude.
  -placetype string
    	The "wof:placetype" to assume for the query point when resolving its parent and hierarchy. (default "venue")
  -spatial-database-uri string
    	A valid whosonfirst/go-whosonfirst-spatial/database URI. Options are: [null:// rtree:// sqlite://] (default "rtree://")
  -strategy string
    	A hierarchy strategy URI, used to choose the parent and hierarchies of the point. Valid schemes are: first://, forgiving://, single://, whosonfirst:// (default "whosonfirst://")
  -verbose
    	Enable verbose (debug) logging.
```

### Spatial databases

The default `rtree://` database is held in memory and starts out empty, so you will need to specify a database containing the records to query. For example, to create a SQLite database with [wof index](../index):

```
$> ./bin/wof index sql \
	-spatial-tables \
	-database-uri 'sql://sqlite?dsn=spatial.db' \
	/usr/local/data/whosonfirst-data-admin-ca
```

`pmtiles://` databases are only supported if `wof` is built with `-tags pmtiles`.

### Examples

```
$> ./bin/wof pip \
	-spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
	-latitude 45.572744 \
	-longitude -73.586295
{
  "wof:parent_id": -1,
  "wof:hierarchy": [
    {
      "venue_id": -1,
      "neighbourhood_id": -1,
      "locality_id": 101736545,
      "region_id": 136251273,
      "continent_id": 102191575,
      "country_id": 85633041,
      "county_id": 890458661
    }
  ],
  "wof:country": "CA"
}
```

This example uses a database containing only the record for Montreal. If nothing is found `wof:parent_id` is -1, `wof:hierarchy` is empty and `wof:country` is an empty string.
