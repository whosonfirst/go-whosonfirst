## wof-placetypes-compile-spec

Compiles individual placetype definitions into a single specification.

The compiler resolves `wof:parent` names to IDs and preserves optional `wof:concordances` as `concordances`. Unlike parents, concordance targets need not be present at compile time. See [Placetype concordances](../../docs/PLACETYPES.md#placetype-concordances).

```
$> wof-placetypes-compile-spec -h
Compiles individual placetype definitions into a single specification.
Usage:
	 wof-placetypes-compile-spec [options]
Valid options are:

  -iterator-source string
    	 (default "/usr/local/whosonfirst/whosonfirst-placetypes/placetypes")
  -iterator-uri string
    	 (default "directory://")
```
