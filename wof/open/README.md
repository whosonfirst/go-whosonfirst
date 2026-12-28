# wof

## wof open

Open records in an editor. The editor is run once for each record, one after the other, and may include arguments (for example `code -w`). See [paths and URIs](../../cmd/wof/README.md#paths-and-uris) for the values which can be passed as arguments.

```
$> ./bin/wof open -h
Open one or more Who's On First documents in a custom editor.
Usage:
	 ./bin/wof path(N) path(N)
  -editor string
    	The editor to use for opening Who's On First records. If empty the value of the EDITOR environment variable will be used.
```

### Examples

From the root of a data repository:

```
$> ./bin/wof open -editor vi 101736545
```
