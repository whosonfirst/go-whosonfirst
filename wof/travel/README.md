## wof travel

Follows relationships between Who's On First records.

```
$> wof travel -h
Usage: wof travel [CMD] [OPTIONS]
Valid commands are: belongsto, id
```

### wof travel belongsto

Finds records with matching `wof:belongsto` values and reports the results, as CSV by default.

```
$> wof travel belongsto -h
Finds records with matching wof:belongsto values and reports the results.
Usage:
	 wof travel belongsto [options] path(N) path(N)
Valid options are:

  -belongs-to value
    	One or more Who's On First IDs that records should belong to.
  -csv-header
    	Include a header row in CSV output (the default format).
  -exclude-placetype value
    	Don't report records with any of these placetypes.
  -ids
    	Emit results as a line-separated list of IDs.
  -include-placetype value
    	Only report records with one of these placetypes.
  -json
    	Emit results formatted as JSON.
  -markdown
    	Emit results formatted as Markdown.
  -mode string
    	A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. (default "repo://")
  -sort
    	Sort results by placetype and then by label.
```

For example:

```
$> wof travel belongsto -belongs-to 85633793 -csv-header -sort /usr/local/data/whosonfirst-data-admin-us
```

### wof travel id

Follows selected record relationships from Who's On First IDs.

```
$> wof travel id -h
Follows selected record relationships from Who's On First IDs.
Usage:
	 wof travel id [options] id(N) id(N)
Valid options are:

  -csv
    	Emit results formatted as a comma-separated values.
  -hierarchies
    	Travel the hierarchies for each ID specified.
  -ids
    	Emit results as a line-separated list of IDs (traveled).
  -markdown
    	Emit results formatted as Markdown.
  -parent
    	Travel the parent ID of each ID specified.
  -singleton
    	Only travel each record once. (default true)
  -source value
    	(Required) One or more valid whosonfirst/go-reader URIs to use to read WOF ID data, which may or may not be part of the sources to graph. This is work in progress.
  -stdin
    	Read IDs to travel from STDIN
  -superseded-by
    	Travel records that supersede each ID specified.
  -supersedes
    	Travel records that are superseded by each ID specified.
  -timings
    	Display timing information
```

Use `-ids`, `-markdown` or `-csv` to choose a different output format. For example:

```
$> wof travel id \
	-source fs:///usr/local/data/whosonfirst-data-admin-us/data \
	-parent \
	-markdown \
	102087579

| step | id | label |
| --- | --- | --- |
| 1 | 102087579 | San Francisco |
| 2 | 85688637 | California |
```
