# wof-tippecanoe-features

Write Who's On First records as input for [tippecanoe](https://github.com/felt/tippecanoe), for example to produce MBTiles or PMTiles databases.

This tool replaces the `features` command in [go-whosonfirst-tippecanoe](https://github.com/whosonfirst/go-whosonfirst-tippecanoe). The Go code is in the [`tippecanoe`](../../tippecanoe/) and [`app/tippecanoe/features`](../../app/tippecanoe/features/) packages. If you are migrating see [UPGRADING_V5](../../docs/UPGRADING_V5.md#go-whosonfirst-tippecanoe).

```
$> make cli-tippecanoe
```

This builds `bin/wof-tippecanoe-features`.

## Usage

```
$> wof-tippecanoe-features -h
Write Who's On First records as input for tippecanoe.
Usage:
	 wof-tippecanoe-features [options] path(N) path(N)
Valid options are:

  -as-spr
    	Replace Feature properties with the Who's On First Standard Places Result (SPR) derived from that feature. (default true)
  -forgiving
    	Do not stop processing when records can not be written.
  -git-exclude value
    	Zero or more repository name prefixes to exclude. Default is whosonfirst-data-admin-alt.
  -git-org string
    	If -iterator-uri is git:// and there are no path arguments, the GitHub organization whose repositories will be cloned. (default "whosonfirst-data")
  -git-prefix value
    	Zero or more repository name prefixes to include. Default is whosonfirst-data-admin.
  -git-repo value
    	Zero or more repositories in -git-org to clone. If empty then repositories are selected using the -git-prefix and -git-exclude flags.
  -include-alt-geoms
    	Write alternate geometry records.
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Available options are: cwd://, directory://, featurecollection://, file://, filelist://, geojsonl://, git://, githubapi://, githuborg://, null://, parquet://, repo:// (default "repo://")
  -query value
    	One or more {PATH}={REGEXP} parameters for filtering records.
  -query-mode string
    	Specify how query filtering should be evaluated. Valid modes are: ALL, ANY (default "ALL")
  -require-polygons
    	Require that geometry type be 'Polygon' or 'MultiPolygon' to be included in output.
  -spr-append-property value
    	Zero or more properties in a given feature to append to SPR output.
  -verbose
    	Enable verbose (debug) logging.
  -writer-uri string
    	A valid whosonfirst/go-writer/v3.Writer URI. Available options are: cwd://, featurecollection://, fs://, io://, jsonl://, null://, parquet://, repo://, stdout:// (default "jsonl://?writer=stdout://")
```

Flags may also be set with `WOF_` environment variables, for example `WOF_REQUIRE_POLYGONS=true`.

## Output

By default records are written to STDOUT as line-separated GeoJSON, which `tippecanoe` can read in parallel (with the `-P` flag). To write a single GeoJSON FeatureCollection instead use `-writer-uri 'featurecollection://?writer=stdout://'`.

## Examples

### Local data

```
$> wof-tippecanoe-features /usr/local/data/whosonfirst-data-admin-us \
	| tippecanoe -P -zg -o us.pmtiles --drop-densest-as-needed
```

### Remote data

Read all the repositories in the [sfomuseum-data](https://github.com/sfomuseum-data) organization whose names start with `sfomuseum-data-maps`, cloning them into `/tmp`:

```
$> wof-tippecanoe-features \
	-iterator-uri 'githuborg:///tmp' \
	'sfomuseum-data://?prefix=sfomuseum-data-maps' \
	| tippecanoe -zg -o sfomuseum.pmtiles
```

### PMTiles databases for spatial queries

To produce a database for the [PMTiles spatial database](../../docs/SPATIAL.md#pmtiles) use `-require-polygons`, which excludes features that are not a `Polygon` or `MultiPolygon`. Keep `-as-spr` enabled (the default) to greatly reduce the size of the database. Pass `-pf` and `-pk` to `tippecanoe` so that no features are dropped. A fixed zoom level of 12 is usually a good balance between the number of features in a tile and the total number of tiles.

```
$> wof-tippecanoe-features \
	-require-polygons \
	-spr-append-property wof:hierarchy \
	/usr/local/data/whosonfirst-data-admin-us \
	| tippecanoe -P -z 12 -pf -pk -o us.pmtiles
```

Alternate geometry records are only written if you pass `-include-alt-geoms`. Leave it off for spatial databases.

### Appending properties to SPR output

A standard places result does not include all of a record's properties, including `wof:hierarchy`. Use one or more `-spr-append-property` flags to copy properties from the original record. The `properties.` prefix is optional.

```
$> wof-tippecanoe-features \
	-spr-append-property properties.src:geom \
	-spr-append-property wof:hierarchy \
	/usr/local/data/sfomuseum-data-architecture
```

### Filtering records

Use the `-query` flag, which is matched against the original record, or the `include` and `exclude` parameters of the `-iterator-uri` flag. See [filtering records](../../docs/ITERATING.md#filtering-records).

```
$> wof-tippecanoe-features \
	-query 'properties.wof:placetype=locality' \
	/usr/local/data/whosonfirst-data-admin-ca
```

## See also

* [Iterating records](../../docs/ITERATING.md)
* https://github.com/felt/tippecanoe
