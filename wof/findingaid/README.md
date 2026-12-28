## wof findingaid

Build and query Who's On First [finding aids](../../findingaid/README.md).

```
$> wof findingaid [CMD] [OPTIONS]
```

Valid commands are `populate`, `read`, `resolve` and `sources`.

### wof findingaid populate

Scans record sources and sends ID-to-repository mappings to a finding aid producer.

```
$> wof findingaid populate -h
Scans record sources and sends ID-to-repository mappings to a finding aid producer.
Usage:
	 ./bin/wof findingaid populate [options] path(N) path(N)
Valid options are:

  -atomic
    	Produce atomic findingaids for each item in a source list. If true then -producer-uri must be a valid URI template containing a '{source}' variable to expand with findingaid name.
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI. (default "repo://")
  -producer-uri string
    	A valid whosonfirst/go-whosonfirst/v5/findingaid/producer URI. (default "csv://?archive=archive.tar.gz")
  -provider-uri string
    	An optional whosonfirst/go-whosonfirst/v5/findingaid/provider URI to use for deriving additional sources.
  -verbose
    	Enable verbose (debug) logging.
```

For example:

```
$> ./bin/wof findingaid populate -producer-uri 'sql://sqlite?dsn=fa.db' /usr/local/data/whosonfirst-data-admin-ca
```

### wof findingaid read

Resolves Who's On First records through a finding aid and reads the corresponding documents.

```
$> wof findingaid read -h
Resolve one or more URIs, using a Who's On First finding aid and read their corresponding Who's On First documents, outputting each to STDOUT.
Usage:
	 ./bin/wof findingaid read [options] uri(N) uri(N)
Valid options are:

  -data-template string
    	A valid URI template to use for resolving final reader URIs. Default is https://raw.githubusercontent.com/whosonfirst-data/{repo}/master/data/
  -reader-uri string
    	A valid findingaid:// (or other whosonfirst/go-reader/v2.Reader) URI. (default "https://data.whosonfirst.org")
```

By default records are read directly from `data.whosonfirst.org`, with no finding aid. Setting `-data-template` uses `data.whosonfirst.org` only to find each record's repository and then reads it using the template. With any other reader, `-data-template` requires a `findingaid://` URI.

```
$> ./bin/wof findingaid read 101736545
```

To use a finding aid instead:

```
$> ./bin/wof findingaid read -reader-uri 'findingaid://sqlite?dsn=fa.db' 101736545
```

### wof findingaid resolve

Looks up the repository containing each requested Who's On First ID.

```
$> wof findingaid resolve -h
Resolves Who's On First IDs through a finding aid.
Usage:
	 ./bin/wof findingaid resolve [options]
Valid options are:

  -id value
    	One or more IDs to resolve
  -resolver-uri string
    	A registered whosonfirst/go-whosonfirst/v5/findingaid/resolver.Resolver URI. (default "reader://?reader=https%3A%2F%2Fdata.whosonfirst.org&strategy=uri")
  -verbose
    	Enable verbose (debug) logging.
```

By default no finding aid is used: each record is read from `data.whosonfirst.org` to find its repository.

```
$> ./bin/wof findingaid resolve -id 101736545
```

To use a finding aid instead:

```
$> ./bin/wof findingaid resolve -resolver-uri 'sqlite://?dsn=fa.db' -id 101736545
```

### wof findingaid sources

Lists iterator sources supplied by a finding aid provider.

```
$> wof findingaid sources -h
Lists iterator sources supplied by a finding aid provider.
Usage:
	 ./bin/wof findingaid sources [options]
Valid options are:

  -provider-uri string
    	A valid whosonfirst/go-whosonfirst/v5/findingaid/provider URI. (default "github://whosonfirst-data")
  -uri-template string
    	An optional URI template, with a {repo} variable, used to format each source.
```
