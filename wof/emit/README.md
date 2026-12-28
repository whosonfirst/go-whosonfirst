# wof

## wof emit

Emit records from one or more [iterator](../../docs/ITERATING.md) sources as GeoJSON, CSV, [Standard Places Result](../../spr) (SPR) or Parquet data. To write records to a [go-writer](https://github.com/whosonfirst/go-writer) target instead use [wof iter-writer](../iterwriter).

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

### Examples

#### CSV

The columns are the properties of an SPR, plus any added with `-csv-append-property`:

```
$> ./bin/wof emit \
	-format csv \
	-csv-append-property name_fra=properties.name:fra_x_preferred.0 \
	-out ca.csv \
	/usr/local/data/whosonfirst-data-admin-ca
```

#### Parquet

```
$> ./bin/wof emit \
	-format parquet \
	-query 'properties.mz:is_current=1' \
	-out venue-ca.parquet \
	/usr/local/data/whosonfirst-data-venue-ca
```

The result can be queried with tools like [DuckDB](https://duckdb.org/):

```
D LOAD spatial;
D SELECT id, placetype, properties->>'wof:name' FROM read_parquet('venue-ca.parquet') LIMIT 5;
```

To create one file for each source and placetype use [wof dist](../dist).

#### SPR

Line-separated SPR records:

```
$> ./bin/wof emit \
	-format spr \
	-query 'properties.wof:name=^Montreal$' \
	/usr/local/data/whosonfirst-data-admin-ca
```

#### FeatureCollection

A GeoJSON FeatureCollection whose features have their original geometry and an SPR as their properties, piped to `ogr2ogr`:

```
$> ./bin/wof emit \
	-format spr-geojson \
	-featurecollection \
	/usr/local/data/whosonfirst-data-admin-ca \
	| ogr2ogr -f parquet ca.parquet /vsistdin/
```

#### Git repositories

```
$> ./bin/wof emit \
	-iterator-uri git:///tmp \
	-format spr \
	https://github.com/sfomuseum-data/sfomuseum-data-architecture.git
```

#### Individual records

With `-iterator-uri -` the arguments are treated like [paths and URIs](../../cmd/wof/README.md#paths-and-uris) for other commands. From the root of a data repository:

```
$> ./bin/wof emit -iterator-uri - -format spr 101736545
```
