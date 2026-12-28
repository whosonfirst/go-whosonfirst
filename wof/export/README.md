# wof

## wof export

"Export-ify" records: assign required and derived properties, validate geometries and format the result. A record which has no changes, other than formatting and `wof:lastmodified`, is written back as it was.

Files are **overwritten** unless you pass `-stdout`. See [paths and URIs](../../cmd/wof/README.md#paths-and-uris) for the values which can be passed as arguments.

```
$> ./bin/wof export -h
"Export-ify" one or more Who's On First records.
Usage:
	 ./bin/wof path(N) path(N)
  -stdout
    	Boolean flag signaling that updated records should be written to STDOUT. If false input files will be overwritten.
```

### Examples

```
$> ./bin/wof export /usr/local/data/whosonfirst-data-admin-ca/data/101/736/545/101736545.geojson
```

Read from STDIN and write to STDOUT:

```
$> cat record.geojson | ./bin/wof export -stdout -
```