# wof

## wof validate

Check that records are valid GeoJSON with valid name, placetype, repository, EDTF date, `mz:is_current` and `name:*` properties. Nothing is printed if every record is valid. The command stops at the first error.

```
$> ./bin/wof validate -h
Validate one or more Who's On First documents.
Usage:
	 ./bin/wof path(N) path(N)
```

### Examples

For example:

```
$> ./bin/wof validate test.geojson
2024/05/20 15:19:34 Failed to run 'validate' command, Failed to validate body for 'test.geojson', Failed to validate name, Failed to derive wof:name from body, Missing wof:name property
```

Or, reading from STDIN:

```
$> curl -s https://data.whosonfirst.org/101/736/545/101736545.geojson | ./bin/wof validate -
```

Records which still use the older EDTF values `open` or `uuuu` are reported as invalid. The current equivalents are `..` and an empty string.
