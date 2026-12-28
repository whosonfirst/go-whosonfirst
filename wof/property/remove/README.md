# wof

## wof remove-property

Remove properties from one or more Who's On First records.

The arguments are sources for the `-iterator-uri` iterator, by default repository directories. **Nothing is saved by default**: set `-writer-uri` to keep the changes. Alternate geometries are skipped.

If `-reader-uri` is set the arguments are IDs or URIs of records, read with that reader instead. See [Edit a record's properties](../../../docs/cookbook/cli/edit-properties.md), including how to open a pull request with `-writer-uri wof-pr://`.

A `-property` path may contain a single `.#.` to remove a key from every item in an array, for example `properties.example.#.id`.

```
$> ./bin/wof remove-property -h
Remove properties from one or more Who's On First records.
Usage:
	./bin/wof [options] path(N) path(N)
Valid options are:
  -exporter-uri string
    	A valid whosonfirst/go-whosonfirst-export/v3.Exporter URI. (default "whosonfirst://")
  -gh-access-token-uri string
    	A gocloud.dev/runtimevar URI (or the path to a file) containing a GitHub API access token. Required if a writer URI is "wof-pr://".
  -gh-fork
    	Create any fork needed by "wof-pr://" without asking. Otherwise you are asked first.
  -gh-pr-owner string
    	A GitHub organization whose fork "wof-pr://" pull requests are made from. If empty, branches are created in the target repository, or in your own fork if you don't have push access.
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI. (default "repo://")
  -property value
    	One or more (fully-qualified) paths for a property to remove.
  -reader-uri string
    	An optional whosonfirst/go-reader URI. If set, records are named by ID or URI and read with this instead of -iterator-uri. "wof-findingaid://" reads from whosonfirst-data.
  -verbose
    	Enable verbose (debug) logging
  -writer-uri string
    	A valid whosonfirst/go-writer/v3.Writer URI. "wof-pr://" opens a pull request. (default "null://")
```

### Examples

For example:

```
$> ./bin/wof remove-property \
	-property properties.media:properties.palette \
	-iterator-uri 'repo://' \
	-writer-uri repo:///usr/local/data/sfomuseum-data-media-collection \
	/usr/local/data/sfomuseum-data-media-collection	
```