# wof-cli

Command-line tool for common Who's On First operations.

## Tools

### wof

To build the `wof` tool, run the following from the root of this repository:

```
$> make cli-wof
```

```
$> ./bin/wof -h
Usage: wof [CMD] [OPTIONS]
Valid commands are:
* centroid
* cessate
* clone
* count
* create
* deprecate
* dist
* edit
* emit
* ensure-property
* experimental
* export
* fetch
* findingaid
* fmt
* geometry
* index
* intersects
* iter-writer
* label-centroid
* merge
* open
* parent
* pip
* placetypes
* property
* rebuild-hierarchy
* remove-property
* repip
* repo
* repos
* show
* supersede
* travel
* uri
* validate
```

_Important: The inputs and outputs for the `wof` tool have not been finalized yet, notably about how files are read and written if updated. You should expect change in the short-term._

#### wof centroid

```
$> ./bin/wof centroid -h
Emit centroids data (source, latitude, longitude) for one or more Who's On First records as CSV-encoded properties.
Usage:
	 ./bin/wof emit [options] path(N) path(N)
```

Examples can be found in [centroid/README.md](../../wof/centroid/README.md#examples)

#### wof cessate

Set `edtf:cessation` and `mz:is_current=0` on one or more records. You can also link them to existing successors or create a superseding copy.

```sh
./bin/wof cessate -reader-uri repo:///path/to/repo -id 1234 -date 2026-01-15 -writer-uri stdout://
```

Details can be found in [cessate/README.md](../../wof/cessate/README.md).

#### wof clone

Copy an existing record to a new Who's On First ID. Use `-supersedes` to link the new record and the original in both directions.

```sh
./bin/wof clone -reader-uri repo:///path/to/repo -id 1234 -writer-uri stdout://
```

Details can be found in [clone/README.md](../../wof/clone/README.md).

#### wof count

Count the records in one or more sources. The default `-iterator-uri` is `repo://`.

```
$> ./bin/wof count /usr/local/data/whosonfirst-data-admin-ca
```

Details can be found in [count/README.md](../../wof/count/README.md)

#### wof create

Create a new stub record. By default `wof create` prompts for values (including `edtf:inception`, `edtf:cessation`, and `mz:is_current`). Use `-non-interactive` to supply them with flags instead. Supports explicit `-geometry` input (`geojson`, `wkb`, `wkt`) and interactive selection when a spatial database returns multiple hierarchies. On success, prints `Created <id> (<rel_path>)` to STDERR.

```sh
./bin/wof create -writer-uri stdout://
```

See [create/README.md](../../wof/create/README.md) for examples and options for deriving the hierarchy from a parent or a spatial database.

#### wof deprecate

```
$> ./bin/wof deprecate -h
Deprecate one or more Who's On First records.
Usage:
	 ./bin/wof [options] path(N) path(N)
  -superseded-by-id -1
    	The ID to supersede each record with. If -1 then this flag will be ignored. (default -1)
  -superseded-by-reader-uri -1
    	A valid whosonfirst/go-reader URI used to load records that are doing the superseding. Required if -superseded-by-id is not -1.
  -superseded-by-writer-uri -1
    	A valid whosonfirst/go-writer URI used to update records that are doing the superseding. Required if -superseded-by-id is not -1.
```

Examples can be found in [deprecate/README.md](../../wof/deprecate/README.md)

#### wof dist

Build distributions of Who's On First data. `wof dist parquet` creates a Parquet file for each source and for each placetype. It accepts the same iterator, Git and query flags as `wof iter-writer`.

```
$> ./bin/wof dist parquet -bucket-uri /usr/local/data/dist /usr/local/data/whosonfirst-data-admin-ca
```

See [dist/README.md](../../wof/dist/README.md) for all the options.

#### wof edit

```
$> ./bin/wof edit -h
Launch a local web server running on a random port hosting a web application for editing one or more Who's On First records.
Usage:
	 ./bin/wof path(N) path(N)
  -ensure-relative-path
    	Boolean flag signaling that each URI should be expanded to its fully-quality WOF-style relative path. This flag is only processed if the -reader-uri flag is not-empty.
  -gh-access-token-uri string
    	A valid GitHub API access token. This is only necessary if -writer-uri is "wof-pr://".
  -map-provider string
    	Valid options are: leaflet, protomaps (default "leaflet")
  -map-tile-uri string
    	A valid Leaflet tile layer URI. See documentation for special-case (interpolated tile) URIs. (default "https://tile.openstreetmap.org/{z}/{x}/{y}.png")
  -protomaps-max-data-zoom int
    	The maximum zoom (tile) level for data in a PMTiles database. Necessary for "over-zooming". (default 15)
  -protomaps-theme string
    	A valid Protomaps theme label. (default "light")
  -reader-uri string
    	An optional whosonfirst/go-reader/v2.Reader URI used to read WOF records from alternate sources. If defined then the -writer-uri flag must also be populated.
  -verbose
    	Enable verbose (debug) logging.
  -writer-uri string
    	An optional whosonfirst/go-writer/v3.Writer URI used to write records to alternate sources. If defined then the -reader-uri flag must also be populated.
```

Examples can be found in [edit/README.md](../../wof/edit/README.md#examples)

#### wof emit

```
$> ./bin/wof emit -h
Emit one or more Who's On First records.
Usage:
	 ./bin/wof emit [options] path(N) path(N)
  -csv-append-property value
    	Zero or more additional properties to append to each CSV row. Properties should be in the format of {COLUMN_NAME}={PATH}. This flag is only honoured if the -format flag has a value of "csv".
  -featurecollection
    	Wrap GeoJSON / spr-geojson output in a GeoJSON FeatureCollection instead of line-separated JSON.
  -forgiving
    	Do not stop processing when errors are encountered.
  -format string
    	Valid options are: csv, geojson, parquet, spr, spr-geojson or [none]. If geojson or none then the raw GeoJSON for each matching record will be emitted.
  -include-alt-geoms
    	Emit alternate geometry records. (default true)
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI. If URI is "-" then this flag will be assigned a value of "file://" whose input will be the expanded URIs derived from additional arguments. Available options are: cwd://, directory://, featurecollection://, file://, filelist://, geojsonl://, git://, githubapi://, githuborg://, null://, parquet://, reader://, repo:// (default "repo://")
  -out string
    	Path to write emitted records to. Use "-" (or empty) to write to STDOUT. (default "-")
  -query value
    	One or more {PATH}={REGEXP} parameters for filtering records.
  -query-mode string
    	Specify how query filtering should be evaluated. Valid modes are: ALL, ANY (default "ALL")
```

Examples can be found in [emit/README.md](../../wof/emit/README.md#examples)

#### wof ensure-property

Ensure typed values for one or more Who's On First records.

```
$> ./bin/wof ensure-property -h
Ensure typed values for one or more Who's On First records.
Usage:
	./bin/wof [options] path(N) path(N)
Valid options are:
  -bool-property-from string
    	A valid tidwall/gjson path used to erive the value of the -bool-property from a property in the same document.
  -boolean-property value
    	One or more {KEY}={VALUE} flags where {KEY} is a valid tidwall/gjson path and {VALUE} is a boolean value.
  -exporter-uri string
    	A valid whosonfirst/go-whosonfirst-export/v3.Exporter URI. (default "whosonfirst://")
  -float-property value
    	One or more {KEY}={VALUE} flags where {KEY} is a valid tidwall/gjson path and {VALUE} is a float(64) value.
  -float-property-from string
    	A valid tidwall/gjson path used to erive the value of the -float-property from a property in the same document.
  -geometry-property value
    	A {KEY}={VALUE} flag indicating the source of the geometry data to assign. Valid options are: wkt={VALID_WKT_GEOMETRY}, geojson={VALID_GEOJSON_GEOMETRY}, file={PATH_TO_GEOJSON_FEATURE}.
  -if-missing
    	Only assign property value if the property key is not set.
  -int-property value
    	One or more {KEY}={VALUE} flag where {KEY} is a valid tidwall/gjson path and {VALUE} is a int(64) value.
  -int-property-from string
    	A valid tidwall/gjson path used to erive the value of the -int-property from a property in the same document.
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI. (default "repo://")
  -string-property value
    	One or more {KEY}={VALUE} flag where {KEY} is a valid tidwall/gjson path and {VALUE} is a string value.
  -string-property-from string
    	A valid tidwall/gjson path used to erive the value of the -string-property from a property in the same document.
  -verbose
    	Enable verbose (debug) logging
  -writer-uri string
    	A valid whosonfirst/go-writer/v3.Writer URI. (default "null://")
```

Examples can be found in [property/ensure/README.md](../../wof/property/ensure/README.md#examples)

#### wof experimental

**Experimental commands may change without notice. Backwards compatibility between releases is not guaranteed.**

Use `wof experimental -h` to list commands. [`wof experimental graph`](../../wof/experimental/README.md) opens a local graph viewer for iterator sources or an existing SQL graph database.

```sh
./bin/wof experimental graph ./whosonfirst-data-admin-ca
```

[`wof experimental validate-relationships`](../../docs/VALIDATING_RELATIONSHIPS.md) checks relationships across a collection of documents. Unlike `wof validate`, it compares each record with the other records in the selection. It is read-only by default.

Use `-format text`, `-format csv` or `-format json` for the same findings on standard output. The summary and any proposed edits go to standard error.

```sh
./bin/wof experimental validate-relationships -format csv ./whosonfirst-data-admin-ca
```

#### wof export

```
> ./bin/wof export -h
"Export-ify" one or more Who's On First records.
Usage:
	 ./bin/wof path(N) path(N)
  -stdout
    	Boolean flag signaling that updated records should be written to STDOUT. If false input files will be overwritten.
```

#### wof fetch

Fetch records by ID and, optionally, their ancestors.

```
$> ./bin/wof fetch -belongs-to all 1360695651
```

Details can be found in [fetch/README.md](../../wof/fetch/README.md)

#### wof findingaid

Build and query [finding aids](../../findingaid/README.md). `populate`, `read`, `resolve` and `sources` are the available commands.

```
$> ./bin/wof findingaid -h
Usage: wof findingaid [CMD] [OPTIONS]
Valid commands are: populate, read, resolve, sources
```

See [findingaid/README.md](../../wof/findingaid/README.md) for all the options.

#### wof fmt

```
$> ./bin/wof fmt -h
Format one or more GeoJSON files according to Who's On First conventions.
Usage:
	 ./bin/wof path(N) path(N)
  -stdout
    	Boolean flag signaling that updated records should be written to STDOUT. If false input files will be overwritten. (default true)
```

Examples can be found in [format/README.md](../../wof/format/README.md#examples)

#### wof geometry

```
$> ./bin/wof geometry -h
Display or update the geometry for one or more Who's On First records.
Usage:
	 ./bin/wof geometry [options] path(N) path(N)
  -action string
    	Valid options are: show, update. (default "show")
  -format string
    	The format of the source geometry (if -action update). Valid options are: geojson. (default "geojson")
  -source string
    	The data source from which to derive a geometry (if -action update). Valid options are: the path to a local file.
  -stdout
    	Boolean flag signaling that updated records should be written to STDOUT. If false input files will be overwritten.
```

Examples can be found in [geometry/README.md](../../wof/geometry/README.md#examples)

#### wof index

Index one or more Who's On First style data sources.

```
$> ./bin/wof index -h
Usage: wof index [TARGET] [OPTIONS]
Valid commands are:
* sql
* opensearch
```

##### wof index sql

Index one or more Who's On First style data sources in to a [database/sql](https://pkg.go.dev/database/sql) compatible database.

```
$> ./bin/wof index sql -h
  -all
    	Index all tables (except the 'search' and 'geometries' tables which you need to specify explicitly)
  -ancestors
    	Index the 'ancestors' tables
  -concordances
    	Index the 'concordances' tables
  -database-uri string
    	A URI in the form of 'sql://{DATABASE_SQL_ENGINE}?dsn={DATABASE_SQL_DSN}'. For example: sql://sqlite?dsn=test.db
  -geojson
    	Index the 'geojson' table
  -geometries
    	Index the 'geometries' table (requires that libspatialite already be installed if using SQLite)
  -index-alt value
    	Zero or more table names where alt geometry files should be indexed.
  -index-relations
    	Index the records related to a feature, specifically wof:belongsto, wof:depicts and wof:involves. Alt files for relations are not indexed at this time.
  -index-relations-reader-uri string
    	A valid go-reader.Reader URI from which to read data for a relations candidate.
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Supported iterator URI schemes are: cwd://,directory://,featurecollection://,file://,filelist://,geojsonl://,git://,githubapi://,githuborg://,null://,parquet://,reader://,repo:// (default "repo://")
  -names
    	Index the 'names' table
  -optimize
    	Attempt to optimize the database before closing connection (default true)
  -processes int
    	The number of concurrent processes to index data with (default 20)
  -properties
    	Index the 'properties' table
  -rtree
    	Index the 'rtree' table
  -search fts5
    	Index the 'search' table. If using the SQLite FTS5 full-text indexer requires the fts5 build tag.
  -spatial-tables
    	If true then index the necessary tables for use with the whosonfirst/go-whosonfirst-spatial-sqlite package.
  -graph-tables
        Select the experimental graph tables (spr, geojson, ancestors, supersedes).
  -spelunker-tables
    	If true then index the necessary tables for use with the whosonfirst/go-whosonfirst-spelunker packages
  -spr
    	Index the 'spr' table
  -strict-alt-files
    	Be strict when indexing alt geometries (default true)
  -supersedes
    	Index the 'supersedes' table
  -verbose
    	Enable verbose (debug) logging
```

##### wof index opensearch

Index one or more Who's On First style data sources in to an OpenSearch index.

```
$> ./bin/wof index opensearch -h
  -client-uri string
    	A valid whosonfirst/go-whosonfirst-database/opensearch/client URI in the form of "opensearch://{OPENSEARCH_HOST}:{OPENSEARCH_PORT}/{OPENSEARCH_INDEX}?{QUERY_PARAMETERS}".
  -create-index
    	Create a new OpenSearch index before indexing records.
  -forgiving
    	Be "forgiving" of failed writes, logging the issue(s) but not triggering errors (default true)
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Supported iterator URI schemes are: cwd://,directory://,featurecollection://,file://,filelist://,geojsonl://,git://,githubapi://,githuborg://,null://,parquet://,reader://,repo:// (default "repo://")
  -verbose
    	Enable verbose (debug) logging
```

Examples can be found in [index/README.md](../../wof/index/README.md)

#### wof intersects

List the records in a spatial database which intersect a geometry.

```
$> ./bin/wof intersects -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' -geometry-type bbox -geometry-value '-122.39,37.61,-122.38,37.63'
```

Details can be found in [intersects/README.md](../../wof/intersects/README.md)

#### wof iter-writer

Copy records from an iterator to a [go-writer](https://github.com/whosonfirst/go-writer) target, writing each record under its Who's On First relative path. Use `wof emit` for output formats (CSV, SPR) which are not writers. The default `-iterator-uri` is `repo://`.

```
$> ./bin/wof iter-writer -writer-uri fs:///usr/local/data/out /usr/local/data/whosonfirst-data-admin-ca
$> ./bin/wof iter-writer -writer-uri parquet:///usr/local/data/ca.parquet /usr/local/data/whosonfirst-data-admin-ca
```

See [iterwriter/README.md](../../wof/iterwriter/README.md) for all the options.

#### wof label-centroid

Calculate a label point from a single GeoJSON feature's geometry rather than its stored centroid properties. The default output is CSV. Use `-geojson` for a new Point feature and `-` to read from STDIN.

```
$> ./bin/wof label-centroid spr/fixtures/85922583.geojson
$> ./bin/wof label-centroid -geojson - < spr/fixtures/85922583.geojson
```

#### wof merge

Update existing records from an external file. Both commands default to writing back to the reader URI. The examples below send the results to standard output instead.

##### wof merge csv

Merge CSV columns into record properties. Use flags such as `-int-field` to specify how to interpret column values.

```sh
./bin/wof merge csv -reader-uri repo:///path/to/repo -writer-uri stdout:// -int-field sfo:level updates.csv
```

##### wof merge featurecollection

Copy selected paths from features in a GeoJSON FeatureCollection.

```sh
./bin/wof merge featurecollection -reader-uri repo:///path/to/repo -writer-uri stdout:// \
  -path geometry -path properties.wof:name updates.geojson
```

Details can be found in [merge/README.md](../../wof/merge/README.md).

#### wof open

Open one or more Who's On First documents in a custom editor.

```
$> ./bin/wof open -h
Open one or more Who's On First documents in a custom editor.
Usage:
	 ./bin/wof path(N) path(N)
  -editor string
    	The editor to use for opening Who's On First records. If empty the value of the EDITOR environment variable will be used.
```

Examples can be found in [open/README.md](../../wof/open/README.md)

#### wof parent

##### wof parent propagate

Set `wof:parent_id` on the target records and update their `wof:hierarchy` and `wof:country` from the parent. By default, hierarchy and country updates continue down to descendants. Copying geometry or `wof:controlled` is optional.

See [parent/README.md](../../wof/parent/README.md) for examples, including how to write changes across multiple repositories.

#### wof pip

Perform a point-in-polygon operation for a latitude/longitude coordinate and emit `wof:parent_id`, `wof:hierarchy`, and `wof:country` as JSON.

```
$> ./bin/wof pip -h
Perform a point-in-polygon operation for a latitude/longitude coordinate and emit wof:parent_id, wof:hierarchy, and wof:country as JSON.
Usage:
	 ./bin/wof pip [options]
  -is-ceased value
    	One or more existential flags (-1, 0, 1) to filter results by.
  -is-current value
    	One or more existential flags (-1, 0, 1) to filter results by.
  -is-deprecated value
    	One or more existential flags (-1, 0, 1) to filter results by.
  -is-superseded value
    	One or more existential flags (-1, 0, 1) to filter results by.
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

Examples can be found in [pip/README.md](../../wof/pip/README.md#examples)

#### wof repip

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

Examples can be found in [repip/README.md](../../wof/repip/README.md)

#### wof placetypes

Query Who's On First placetypes and the relationships between them. `ancestors`, `children`, `descendants`, `is-valid` and `list` are the available commands.

```
$> ./bin/wof placetypes -h
Usage: wof placetypes [CMD] [OPTIONS]
Valid commands are: ancestors, children, descendants, is-valid, list
```

See [placetypes/README.md](../../wof/placetypes/README.md) for all the options.

#### wof property

Print one or more properties for one or more Who's On First IDs.

```
$> wof property -h
Print one or more properties for one or more Who's On First IDs.
Usage:
	 wof path(N) path(N)
  -format string
    	Valid options are: csv. If empty then properties will printed as a new-line separated list.
  -path value
    	One or more valid tidwall/gjson paths to extract from each document
  -prefix string
    	If not empty this prefix will be appended (and separated by a ".") to each -path argument
```

Examples can be found in [property/README.md](../../wof/property/README.md#examples)

##### wof property rename

Rename a property using fully qualified GJSON paths. Records without the old property are skipped. The default writer is `null://`.

```sh
./bin/wof property rename -old-property properties.example:old -new-property properties.example:new \
  -writer-uri stdout:// /path/to/repo
```

#### wof rebuild-hierarchy

Rebuild the wof:hierarchy property one or more Who's On First records.

```
$> ./bin/wof rebuild-hierarchy -h
Rebuild the wof:hierarchy property one or more Who's On First records.
Usage:
	./bin/wof [options] path(N) path(N)
Valid options are:
  -exporter-uri string
    	A valid whosonfirst/go-whosonfirst-export/v3.Exporter URI. (default "whosonfirst://")
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI. (default "repo://")
  -parent-id value
    	One or more explicit parent IDs to use for deriving hierarchies. The default is to use each record's wof:parent_id value.
  -parent-reader-uri string
    	A valid whosonfirst/go-reader/v2.Reader URI. (default "https://data.whosonfirst.org")
  -verbose
    	Enable verbose (debug) logging
  -writer-uri string
    	A valid whosonfirst/go-writer/v3.Writer URI. (default "null://")
```

Examples can be found in [hierarchy/rebuild/README.md](../../wof/hierarchy/rebuild/README.md)

#### wof remove-property

Remove properties from one or more Who's On First records.

```
$> ./bin/wof remove-property -h
Remove properties from one or more Who's On First records.
Usage:
	./bin/wof [options] path(N) path(N)
Valid options are:
  -exporter-uri string
    	A valid whosonfirst/go-whosonfirst-export/v3.Exporter URI. (default "whosonfirst://")
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI. (default "repo://")
  -property value
    	One or more (fully-qualified) paths for a property to remove.
  -verbose
    	Enable verbose (debug) logging
  -writer-uri string
    	A valid whosonfirst/go-writer/v3.Writer URI. (default "null://")
```

Examples can be found in [property/remove/README.md](../../wof/property/remove/README.md#examples)

#### wof repo

Maintain local Who's On First repositories. See [repo/README.md](../../wof/repo/README.md) for examples, including how to write changes back to each source repository.

##### wof repo ensure-data

Ensure each repository has a `data/` directory. If it is empty, create a placeholder (by default `.gitkeep`) so Git tracks it.

```sh
./bin/wof repo ensure-data /path/to/repo-a /path/to/repo-b
```

##### wof repo fix-types

Find and correct JSON type errors such as IDs encoded as strings. The default writer is `null://`, so this example reports problems without modifying files.

```sh
./bin/wof repo fix-types /path/to/repo
```

##### wof repo migrate

Migrate records from one or more source repo:// repositories to a target repo:// repository.

```sh
./bin/wof repo migrate -h
Migrate records from one or more source repo:// repositories to a target repo:// repository.
Usage:
	./bin/wof repo migrate [options] source-repo(n) source-repo(n)
Valid options are:
  -deprecated
    	Only migrate records with a properties.edtf:deprecated property.
  -dry-run
    	Preview records that would be migrated without writing to target or removing from source. (default true)
  -exporter-uri string
    	A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI. (default "whosonfirst://")
  -iterator-uri string
    	A valid repo:// iterate.Iterator URI. (default "repo://")
  -query value
    	One or more {PATH}={REGEXP} parameters for filtering records to migrate.
  -query-mode string
    	Specify how query filters should be evaluated. Valid modes are: ALL, ANY. (default "ALL")
  -target string
    	A local Who's On First data repository where records will be migrated to.
  -verbose
    	Enable verbose (debug) logging.
```

##### wof repo re-export

Re-export every record returned by the iterator using a Who's On First exporter. Specify a writer to keep the results; the default is `null://`.

```sh
./bin/wof repo re-export -writer-uri stdout:// /path/to/repo
```

#### wof repos

List repositories for the Who's On First (or other GitHub) organization.

```
$> ./bin/wof repos -h
List repositories for the Who's On First (or other GitHub) organization.
Usage:
	 ./bin/wof [options]
  -ensure-commits
    	Ensure that 1 or more files have been updated in the last commit
  -exclude value
    	Exclude repositories with this prefix
  -exclude-archived
    	Exclude repos that have been archived.
  -forked
    	Only include repositories that have been forked
  -not-forked
    	Only include repositories that have not been forked
  -org string
    	The name of the organization to clone repositories from (default "whosonfirst-data")
  -prefix value
    	Limit repositories to only those with this prefix
  -token string
    	A valid GitHub API access token
  -updated-since string
    	A valid Unix timestamp or an ISO8601 duration string (months are currently not supported)
  -verbose
    	Enable verbose (debug) logging
```

Examples can be found in [repos/README.md](../../wof/repos/README.md#examples)

#### wof show

Command-line tool for serving GeoJSON features from an on-demand web server.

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

Examples can be found in [show/README.md](../../wof/show/README.md#examples)

#### wof supersede

Supersede one or more Who's On First record and update the records superseding them.

```
$> ./bin/wof supersede -h
Supersede one or more Who's On First record and update the records superseding them.
Usage:
	 ./bin/wof [options] path(N) path(N)
  -deprecated
    	Each record being superseded should also be marked as deprecated.
  -parent-id int
    	The parent ID to assign to the new record. (default -1)
  -parent-reader-uri -1
    	A valid whosonfirst/go-reader URI used to load parent records if -superseded-id is -1. Required if -parent-id is not `-1`. (default "null://")
  -superseding-id -1
    	The ID to supersede each record with. If -1 then each record will be cloned and the new ID of the clone will be used as the superseding_id. (default -1)
  -superseding-reader-uri -1
    	A valid whosonfirst/go-reader URI used to load records that are doing the superseding. Required if -superseding-id is not -1.
  -superseding-writer-uri string
    	A valid whosonfirst/go-writer URI used to write new or updated records that are doing the superseding. Required.
```

Examples can be found in [supersede/README.md](../../wof/supersede/README.md#examples)

#### wof travel

Follow relationships between records. Valid commands are `belongsto` and `id`.

```
$> ./bin/wof travel belongsto -belongs-to 85633793 /usr/local/data/whosonfirst-data-admin-us
$> ./bin/wof travel id -source fs:///usr/local/data/whosonfirst-data-admin-us/data -parent -markdown 102087579
```

Details can be found in [travel/README.md](../../wof/travel/README.md)

#### wof uri

Print the nested URI for one or more Who's On First IDs.

```
$> ./bin/wof uri -h
Print the nested URI for one or more Who's On First IDs.
Usage:
	 ./bin/wof path(N) path(N)
  -prefix string
    	An optional prefix to append to the final URI.
```

Examples can be found in [uri/README.md](../../wof/uri/README.md#examples)

#### wof validate

Validate one or more Who's On First documents.

```
$> ./bin/wof validate -h
Validate one or more Who's On First documents.
Usage:
	 ./bin/wof path(N) path(N)
```

Examples can be found in [validate/README.md](../../wof/validate/README.md#examples)

## Paths and URIs

The default behaviour for the `wof` command is to assume that all the URIs it is passed are paths on the local computer.

That being said all the tool also "expand" each path using the [uris.ExpandURIsWithCallback](../../wof/uris/uris.go) method which allows for more sophisticated behaviour in the future.

### Expansions

Currently there is only two supported "expansions":

1. Treating bare numbers as Who's On First IDs, resolving them to their relative path and looking for that file in a parent "data" directory inside the current working directory. Basically it's a shortcut for resolving a Who's On First record to its GeoJSON representation inside a `whosonfirst-data` repository.
2. URIs prefixed with `repo://` are treated as the path to a Who's On First repository, which is read using the `repo://` [iterator](../../docs/ITERATING.md), and all the records in that repository will be processed.

Eventually there may be other "expansions" most notably support for the Go `./...` syntax to process all the Who's On First records in the current working directory.

## Advanced

### Build tags

Features and functionality are enable through the use of (Go language) build tags. By default the proverbial "kitchen sink" (meaning all features and functionality) is enabled but you can compile your own more limited copy of the `wof` through the use of `no_{FEATURE}` build tags.

For example to build the `wof` command line tool without the `wof show` and `wof edit` commands you would do this:

```
$> go build -mod vendor -ldflags="-s -w" -tags no_show,no_edit -o bin/wof cmd/wof/main.go
```

#### Available build tags

##### no_centroid

Disable the `wof centroid` command.

##### no_cessate

Disable the `wof cessate` command.

##### no_clone

Disable the `wof clone` command.

##### no_count

Disable the `wof count` command.

##### no_create

Disable the `wof create` command.

##### no_deprecate

Disable the `wof deprecate` command.

##### no_dist

Disable the `wof dist` command.

##### no_edit

Disable the `wof edit` command.

##### no_emit

Disable the `wof emit` command.

##### no_ensure_property

Disable the `wof ensure-property` command.

##### no_experimental

Disable the `wof experimental` command group, including `graph` and `validate-relationships`.

##### no_export

Disable the `wof export` command.

##### no_fetch

Disable the `wof fetch` command.

##### no_findingaid

Disable the `wof findingaid` command.

##### no_format

Disable the `wof fmt` command.

##### no_geometry

Disable the `wof geometry` command.

##### no_index

Disable the `wof index` command.

##### no_intersects

Disable the `wof intersects` command.

##### no_iter_writer

Disable the `wof iter-writer` command.

##### no_iterator_git

Disable the `git://` iterator.

This affects the `wof count`, `wof dist`, `wof emit` and `wof iter-writer` commands.

##### no_iterator_org

Disable the `githuborg://` iterator.

This affects the `wof dist`, `wof emit` and `wof iter-writer` commands.

##### no_label_centroid

Disable the `wof label-centroid` command.

##### no_merge

Disable the `wof merge` command group.

##### no_open

Disable the `wof open` command.

##### no_parent

Disable the `wof parent` command group.

##### no_pip

Disable the `wof pip` command.

##### no_placetypes

Disable the `wof placetypes` command.

##### no_property

Disable the `wof property` command, including `wof property rename`.

##### no_rebuild_hierarchy

Disable the `wof rebuild-hierarchy` command.

##### no_remove_property

Disable the `wof remove-property` command.

##### no_repip

Disable the `wof repip` command.

##### no_repo

Disable the `wof repo` command group. This does not disable `wof repos`.

##### no_repos

Disable the `wof repos` command.

##### no_show

Disable the `wof show` command.

##### no_spatial_pmtiles

Disable import of the [whosonfirst/go-whosonfirst-spatial-pmtiles](https://github.com/whosonfirst/go-whosonfirst-spatial-pmtiles) package.

This affects the `wof intersects` and `wof pip` commands.

##### no_spatial_sqlite

Disable import of the [whosonfirst/go-whosonfirst-spatial-sqlite](https://github.com/whosonfirst/go-whosonfirst-spatial-sqlite) package.

This affects the `wof intersects` and `wof pip` commands.

##### no_supersede

Disable the `wof supersede` command.

##### no_travel

Disable the `wof travel` command.

##### no_uri

Disable the `wof uri` command.

##### no_validate

Disable the `wof validate` command.

## See also

* https://github.com/whosonfirst/go-whosonfirst