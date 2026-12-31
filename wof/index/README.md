# wof

## wof index

Index Who's On First records in a database.

```
$> wof index [TARGET] [OPTIONS]
```

The targets are `sql` and `opensearch`. Flags must come before paths.

## sql

Index records in a SQLite, MySQL or PostgreSQL database. All three drivers are built in; no build tags are needed. See the [database documentation](../../docs/DATABASES.md) for the tables, [table presets](../../docs/DATABASES.md#table-presets) and the features each engine supports.

```
$> ./bin/wof index sql -h
Indexes Who's On First records in SQL tables.
Usage:
	 ./bin/wof [options] path(N) path(N)
Valid options are:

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
    	The number of concurrent processes to index data with (default 36)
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

Despite what the help text says:

* `-search` does not need a build tag.
* The default number of `-processes` depends on the number of CPUs on your computer.
* `-geometries` does not work with the built-in SQLite driver, which can not load SpatiaLite.

### Examples

Create a SQLite database with the `spr` and `properties` tables:

```
$> ./bin/wof index sql \
	-database-uri 'sql://sqlite?dsn=ca.db' \
	-spr \
	-properties \
	/usr/local/data/whosonfirst-data-admin-ca
```

Create the tables used by the Spelunker from records in two repositories:

```
$> ./bin/wof index sql \
	-database-uri 'sql://sqlite?dsn=spelunker.db' \
	-spelunker-tables \
	/usr/local/data/whosonfirst-data-admin-ca \
	/usr/local/data/whosonfirst-data-admin-us
```

## opensearch

Index records in an [OpenSearch](https://opensearch.org/) database.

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

The `-client-uri` parameters are `username`, `password`, `aws-credentials-uri`, `require-tls`, `insecure` and `debug`. HTTP is used unless the port is 443 or `require-tls` is true.

For example:

```
$> ./bin/wof index opensearch \
	-create-index \
	-client-uri 'opensearch://localhost:9200/spelunker?username=admin&password={PASSWORD}&require-tls=true&insecure=true' \
	/usr/local/data/whosonfirst-data-admin-ca
```
