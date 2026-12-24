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

The `-spatial-database-uri` flag is required. See [wof pip](../pip) for how to create a database. Despite what the help text says, `pmtiles://` URIs are only supported if `wof` is built with `-tags pmtiles`.

Arguments are file paths, or `-` for STDIN. Unlike most `wof` commands, IDs and `repo://` URIs are not expanded.

Records are written to STDOUT by default; pass `-stdout=false` to update files in place. Records whose values do not change are not written at all. A `-placetype` value is saved in the updated record.

## Example

```sh
./bin/wof repip \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  -export \
  -stdout=false \
  /path/to/record.geojson
```
