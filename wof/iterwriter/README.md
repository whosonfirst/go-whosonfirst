## wof iter-writer

Copy Who's On First records from an [iterator](../../docs/ITERATING.md) to a [go-writer](https://github.com/whosonfirst/go-writer) target, writing each record under its Who's On First relative path. The path is derived from the record's filename or, if that is not a Who's On First filename (for example when using the `geojsonl://` or `featurecollection://` iterators), from its `wof:id` and `src:alt_label` properties.

`wof iter-writer` only writes to things which implement the `go-writer` interface. Use [wof emit](../emit) for output formats like CSV and SPR.

```
$> wof iter-writer -h
Copy Who's On First records from an iterator to a writer.
Usage:
	 wof iter-writer [options] path(N) path(N)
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
  -query value
    	One or more {PATH}={REGEXP} parameters for filtering records.
  -query-mode string
    	Specify how query filtering should be evaluated. Valid modes are: ALL, ANY (default "ALL")
  -verbose
    	Enable verbose (debug) logging.
  -writer-uri string
    	A valid whosonfirst/go-writer/v3.Writer URI (required). Any "{repo}" string is replaced by the name of each source, creating one writer per source. Available options are: cwd://, featurecollection://, fs://, githubapi-branch://, githubapi-pr://, githubapi-tree://, githubapi://, io://, jsonl://, null://, opensearch2://, opensearch://, parquet://, repo://, sqlite://, stdout://, wof-cli://
```

### Examples

Write the current records in a repository to a Parquet file:

```
$> wof iter-writer \
	-writer-uri parquet:///usr/local/data/ca.parquet \
	-query 'properties.mz:is_current=1' \
	/usr/local/data/whosonfirst-data-admin-ca
```

Clone repositories from GitHub and create one Parquet file for each:

```
$> wof iter-writer \
	-iterator-uri git:///tmp \
	-writer-uri 'parquet:///usr/local/data/parquet/{repo}.parquet' \
	-git-repo whosonfirst-data-admin-ca \
	-git-repo whosonfirst-data-admin-us
```

Without any `-git-repo` flags all the repositories in `-git-org` matching `-git-prefix` and `-git-exclude` are used. Without `{repo}` in the `-writer-uri` value all the sources are written to the same target.
