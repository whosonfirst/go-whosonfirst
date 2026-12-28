## wof dist

Build distributions of Who's On First data.

```
$> wof dist [TYPE] [OPTIONS]
```

The only type at the moment is `parquet`.

### wof dist parquet

Create one Parquet file for each source, named `{source}.parquet`, and one for each placetype, named `whosonfirst-data-{placetype}.parquet`, in the `-bucket-uri` bucket. All the files are written in a single pass over the sources. Once they are all complete, `index.json` and `index.html` files describing them are written to the same bucket.

By default the index files only describe the files created by that run, so files from earlier runs drop out of them. Use `-indices-from-bucket` to describe every Parquet file of Who's On First records at the top level of the bucket, where new files are created. Other Parquet files are left out with a warning. A `.parquet` file that can't be read is an error and the index files are not updated. The `created` value of a file from an earlier run is its modification time.

The required `-bucket-uri` flag is one of:

| Value | Files are created in |
| --- | --- |
| A local folder, for example `/usr/local/data/dist` | That folder, which must exist. |
| `cwd://` | The current directory. Use `cwd:///{folder}` (three slashes) for an existing folder inside it; `cwd://{folder}` (two slashes) is an error. |
| A [gocloud.dev/blob](https://gocloud.dev/howto/blob/) bucket URI | That bucket. The supported schemes are `file://`, `s3://` and `s3blob://` (see [aaronland/gocloud](https://github.com/aaronland/gocloud)). A `file://` folder must exist unless the URI has `create_dir=true`. |

Local files are first written to the system's temporary folder and then renamed. If the destination is on a different filesystem, for example an external drive, the rename fails; add `?no_tmp_dir=true` to the folder path or URI.

A record is added to the placetype files for the values of both its `wof:placetype` and `wof:placetype_alt` properties, except that no `whosonfirst-data-custom.parquet` file is created. The `placetype` column is always the `wof:placetype` value, so some rows in `whosonfirst-data-terminal.parquet`, for example, may have a `placetype` of `custom`. Records with neither property are only written to the source file, except for alternate geometries.

A source named like one of the placetype files, for example `whosonfirst-data-region`, is an error if that placetype file is also created.

Most alternate geometries have neither property. They are added to the placetype files of the record with the same `wof:id`, after all the sources have been read, with that record's `wof:placetype` in the `placetype` column. Their `properties` are not changed, so a placetype file may have several rows with the same `id`. The `uri` column tells them apart: it is `{id}.geojson` for a record and `{id}-alt-{label}.geojson` for an alternate geometry, using the label in its `src:alt_label` property. If the matching record isn't part of the same run the alternate geometry is only written to its source file, and the number of these is logged. Use `-include-alt-geoms=false` to leave out alternate geometries altogether.

`-query` filters apply to alternate geometries too. Since they usually lack the properties being queried, for example `wof:placetype` or `mz:is_current`, a query on those properties will leave them out.

While running, alternate geometries are tracked in a temporary SQLite database, `alternates-*.db.tmp`, in the system's temporary folder (set `TMPDIR` to change it on Unix-like systems). It is removed afterwards unless the process is killed.

It accepts the same iterator, Git and query flags as [wof iter-writer](../iterwriter).

```
$> wof dist parquet -h
Create a Parquet file for each source, and for each placetype, of Who's On First records.
Usage:
	 wof dist parquet [options] path(N) path(N)
  -bucket-uri string
    	Where files are created: a bucket URI (file://, s3://, s3blob://), the path of a local folder or cwd:// for the current directory (required).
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
  -indices-from-bucket
    	Derive indices (HTML/JSON) from all Parquet files in target bucket, not just those newly created.
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Available options are: cwd://, directory://, featurecollection://, file://, filelist://, geojsonl://, git://, githubapi://, githuborg://, null://, parquet://, reader://, repo:// (default "repo://")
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
	-bucket-uri /usr/local/data/dist \
	/usr/local/data/whosonfirst-data-admin-ca \
	/usr/local/data/whosonfirst-data-admin-us
```

Clone all the administrative repositories from GitHub:

```
$> wof dist parquet \
	-iterator-uri git:///tmp \
	-bucket-uri /usr/local/data/dist
```

Write to an S3 bucket:

```
$> wof dist parquet \
	-bucket-uri 's3blob://{BUCKET}?region={REGION}&credentials={CREDENTIALS}' \
	/usr/local/data/whosonfirst-data-admin-ca
```

#### Using distributions from Go

`distribution.NewDistribution` requires the bucket to write to. The caller opens it, imports its driver and closes it after closing the distribution. Importing `github.com/whosonfirst/go-whosonfirst/v5/parquet` registers the `parquet://` scheme:

```go
d, err := distribution.NewDistribution(ctx, "parquet://?no-placetypes=true", bucket)
```

The URI only configures how files are built, so it can not have a host or a path. All the parameters are optional and their values must be URL query escaped.

| Parameter | Description |
| --- | --- |
| `database-engine` | The `sql.Open` driver name of an empty SQLite database used to match alternate geometries to placetypes. The program must import the driver. Used with `database-dsn`. |
| `database-dsn` | The data source name of that database. Used with `database-engine`. |
| `placetypes-prefix` | The start of the name of every placetype file. The default is `whosonfirst-data-`. |
| `no-placetypes` | If true, only source files are created. The default is false. |

#### Commit results

`Commit` returns a `distribution.InfoList` with a `distribution.Info` struct for each source and placetype file created, sorted by name. Each has the file's `Name`, its `Size` in bytes, its `Created` time as a Unix timestamp and its number of `Records`.

Both types have `AsJSON` and `AsHTML` methods which write to an `io.Writer`. `wof dist` saves the `InfoList` output as `index.json` and `index.html`, which links to `index.json`. `index.html` also has a table describing the columns, which `InfoList.AsHTML` generates from the `parquet` and `description` tags of the struct passed to it, here `parquet.Record`. Distributions do not write these files themselves.

#### Output files

* Existing files with the same name, including `index.json` and `index.html`, are replaced. Other files are left alone, including files for placetypes which no longer have any records.
* The index files only list the files created by that run. If a run fails they are not updated, although any completed source files are kept.
* The placetype files only contain records from the sources named in that run. To update them after one source changes, run all the sources again. Previously created source files can be read using `-iterator-uri parquet://`.
* Each source file is created when its source is finished and the placetype files are created once every source has succeeded. Until then any existing file is left as it is. While being written, files have temporary names ending in `.tmp`.
* Memory is limited by writing a row group to a source file for every 128MB of records, and by sharing 512MB between all the placetype files. Actual memory use is higher than these figures.
