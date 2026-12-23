## wof dist

Build distributions of Who's On First data.

```
$> wof dist [TYPE] [OPTIONS]
```

The only type at the moment is `parquet`.

### wof dist parquet

Create one Parquet file for each source, named `{source}.parquet`, and one for each placetype, named `wof-{placetype}.parquet`, in the `-output` folder. All the files are written in a single pass over the sources.

A record is added to the placetype files for the values of both its `wof:placetype` and `wof:placetype_alt` properties, except that no `wof-custom.parquet` file is created. The `placetype` column is always the `wof:placetype` value, so some rows in `wof-terminal.parquet`, for example, may have a `placetype` of `custom`. Records with neither property are only written to the source file, except for alternate geometries.

Most alternate geometries have neither property. They are added to the placetype files of the record with the same `wof:id`, after all the sources have been read, with that record's `wof:placetype` in the `placetype` column. Their `properties` are not changed, so a placetype file may have several rows with the same `id`. The `uri` column tells them apart: it is `{id}.geojson` for a record and `{id}-alt-{label}.geojson` for an alternate geometry, using the label in its `src:alt_label` property. If the matching record isn't part of the same run the alternate geometry is only written to its source file, and the number of these is logged. Use `-include-alt-geoms=false` to leave out alternate geometries altogether.

`-query` filters apply to alternate geometries too. Since they usually lack the properties being queried, for example `wof:placetype` or `mz:is_current`, a query on those properties will leave them out.

While running, alternate geometries are tracked in a temporary SQLite database, `alternates-*.db.tmp`, in the `-output` folder. It is removed afterwards unless the process is killed.

It accepts the same iterator, Git and query flags as [wof iter-writer](../iterwriter).

```
$> wof dist parquet -h
Create a Parquet file for each source, and for each placetype, of Who's On First records.
Usage:
	 wof dist parquet [options] path(N) path(N)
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
    	Write alternate geometry records. (default true)
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Available options are: cwd://, directory://, featurecollection://, file://, filelist://, geojsonl://, git://, githubapi://, githuborg://, null://, parquet://, reader://, repo:// (default "repo://")
  -output string
    	The folder where Parquet files are created (required).
  -query value
    	One or more {PATH}={REGEXP} parameters for filtering records.
  -query-mode string
    	Specify how query filtering should be evaluated. Valid modes are: ALL, ANY (default "ALL")
  -verbose
    	Enable verbose (debug) logging.
```

#### Examples

```
$> wof dist parquet \
	-output /usr/local/data/dist \
	/usr/local/data/whosonfirst-data-admin-ca \
	/usr/local/data/whosonfirst-data-admin-us
```

Clone all the administrative repositories from GitHub:

```
$> wof dist parquet \
	-iterator-uri git:///tmp \
	-output /usr/local/data/dist
```

#### Output files

* Existing files with the same name are replaced. Other files are left alone, including files for placetypes which no longer have any records.
* The placetype files only contain records from the sources named in that run. To update them after one source changes, run all the sources again. Previously created source files can be read using `-iterator-uri parquet://`.
* Files are written with a `.tmp` suffix. Each source file is renamed when its source is finished and the placetype files are renamed once every source has succeeded.
* Memory is limited by writing a row group to a source file for every 128MB of records, and by sharing 512MB between all the placetype files. Actual memory use is higher than these figures.
