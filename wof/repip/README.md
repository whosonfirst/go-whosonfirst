# repip

Perform point-in-polygon and `wof:hierarchy` update operations on one or more Who's On First records.

```
$> ./bin/wof repip -h
Perform point-in-polygon and wof:hierarchy update operations on one or more Who's On First records.
Usage:
	 ./bin/wof repip [options] path(N) path(N)
  -export
    	"Export-ify" each record after point-in-polygon operations are complete.
  -gh-access-token-uri string
    	A gocloud.dev/runtimevar URI (or the path to a file) containing a GitHub API access token. Required if a writer URI is "wof-pr://".
  -gh-fork
    	Create any fork needed by "wof-pr://" without asking. Otherwise you are asked first.
  -gh-pr-owner string
    	A GitHub organization whose fork "wof-pr://" pull requests are made from. If empty, branches are created in the target repository, or in your own fork if you don't have push access.
  -placetype string
    	Assign this value as the "wof:placetype" property before performing point-in-polygon operations.
  -reader-uri string
    	An optional whosonfirst/go-reader URI used to read records, which are then named by ID or URI rather than local path. "wof-findingaid://" reads from whosonfirst-data. Requires -writer-uri.
  -spatial-database-uri string
    	A valid whosonfirst/go-whosonfirst-spatial/database URI. By default 'pmtiles://' and 'sqlite://' spatial database URIs are supported.
  -stdout
    	Boolean flag signaling that updated records should be written to STDOUT. (default true)
  -strategy string
    	A hierarchy strategy URI, used to choose the parent and hierarchies of each record. Valid schemes are: first://, forgiving://, single://, whosonfirst:// (default "whosonfirst://")
  -writer-uri string
    	An optional whosonfirst/go-writer URI used to write updated records. "wof-pr://" opens a pull request. If set, -stdout is ignored and records are always exported.
```

The `-spatial-database-uri` flag is required. See [wof pip](../pip) for how to create a database. Despite what the help text says, `pmtiles://` URIs are only supported if `wof` is built with `-tags pmtiles`.

Arguments are file paths, or `-` for STDIN. Unlike most `wof` commands, IDs and `repo://` URIs are not expanded. The exception is `-reader-uri`, with which the arguments are IDs or URIs: see [Change a record's parent and hierarchy](../../docs/cookbook/cli/reparent-record.md).

Records are written to STDOUT by default; pass `-stdout=false` to update files in place. Records whose values do not change are not written at all. A `-placetype` value is saved in the updated record.

## Example

```sh
./bin/wof repip \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  -export \
  -stdout=false \
  /path/to/record.geojson
```
