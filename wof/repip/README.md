# repip

Perform point-in-polygon and `wof:hierarchy` update operations on one or more Who's On First records.

```
$> ./bin/wof repip -h
Perform point-in-polygon and wof:hierarchy update operations on one or more Who's On First records.
Usage:
	 ./bin/wof repip [options] path(N) path(N)
  -export
    	"Export-ify" each record after point-in-polygon operations are complete.
  -placetype string
    	Assign this value as the "wof:placetype" property before performing point-in-polygon operations.
  -spatial-database-uri string
    	A valid whosonfirst/go-whosonfirst-spatial/database URI. By default 'pmtiles://' and 'sqlite://' spatial database URIs are supported.
  -stdout
    	Boolean flag signaling that updated records should be written to STDOUT. (default true)
  -strategy string
    	A hierarchy strategy URI, used to choose the parent and hierarchies of each record. Valid schemes are: first://, forgiving://, single://, whosonfirst:// (default "whosonfirst://")
```

## Example

```sh
./bin/wof repip \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  -export \
  /path/to/record.geojson
```
