## wof count

Counts records from one or more sources using a configured iterator.

```
$> wof count -h
Count files in one or more whosonfirst/go-whosonfirst/v5/iterate.Iterator sources.
Usage:
	 wof count [options] uri(N) uri(N)
Valid options are:

  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Supported iterator URI schemes are: cwd://,directory://,featurecollection://,file://,filelist://,geojsonl://,git://,githubapi://,githuborg://,null://,parquet://,reader://,repo:// (default "repo://")
  -verbose
    	Enable verbose (debug) logging.
```

For example:

```
$> wof count /usr/local/data/whosonfirst-data-admin-ca
```

See [ITERATING.md](../../docs/ITERATING.md) for details about iterators.
