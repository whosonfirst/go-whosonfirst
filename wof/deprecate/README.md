# wof

## wof deprecate

Deprecate one or more Who's On First records. Each record has `edtf:deprecated` set to today's date and `mz:is_current` set to 0, and is updated **in place** unless `-writer-uri` is set. To deprecate records in whosonfirst-data with a pull request see [Deprecate a record](../../docs/cookbook/cli/deprecate-record.md).

If `-superseded-by-id` is set that ID is added to each record's `wof:superseded_by` property, and each record's ID is added to the `wof:supersedes` property of the superseding record.

```
$> ./bin/wof deprecate -h
Deprecate one or more Who's On First records.
Usage:
	 ./bin/wof [options] path(N) path(N)
  -gh-access-token-uri string
    	A gocloud.dev/runtimevar URI (or the path to a file) containing a GitHub API access token. Required if a writer URI is "wof-pr://".
  -gh-fork
    	Create any fork needed by "wof-pr://" without asking. Otherwise you are asked first.
  -gh-pr-owner string
    	A GitHub organization whose fork "wof-pr://" pull requests are made from. If empty, branches are created in the target repository, or in your own fork if you don't have push access.
  -reader-uri string
    	An optional whosonfirst/go-reader URI used to read the records being deprecated, which are then named by ID or URI rather than local path. "wof-findingaid://" reads from whosonfirst-data. Requires -writer-uri.
  -superseded-by-id -1
    	The ID to supersede each record with. If -1 then this flag will be ignored. (default -1)
  -superseded-by-reader-uri -1
    	A valid whosonfirst/go-reader URI used to load records that are doing the superseding. Defaults to -reader-uri. Required if -superseded-by-id is not -1.
  -superseded-by-writer-uri -1
    	A valid whosonfirst/go-writer URI used to update records that are doing the superseding. Defaults to -writer-uri. Required if -superseded-by-id is not -1.
  -writer-uri string
    	An optional whosonfirst/go-writer URI used to write the records being deprecated. "wof-pr://" opens a pull request. The default is to update local files in place.
```

### Examples

```
$> wof deprecate 1377455275
```

##### "reader" and "writer" URIs

The `wof` tool has its own internal logic for [deriving paths for reading and writing input documents](../../cmd/wof/README.md#paths-and-uris).

That being the case by the time a document URI is resolved at the command layer there is not necessarily enough information to write documents _related_ to the document currently being processed. Further even if that context is known it may not be appropriate. For example, if a document in the `sfomuseum-data-wayfinding` repository is being superseded and the new document is parented by a document in the `sfomuseum-data-architecture` repository (using the `-parent-id` flag) then there is nothing in the `sfomuseum-data-wayfinding` context to know where to find that record.

Hence the `-superseded-by-reader-uri` and `-superseded-by-writer-uri` flags. These are expected to be valid [whosonfirst/go-reader.Reader](https://github.com/whosonfirst/go-reader) and [whosonfirst/go-writer.Writer](https://github.com/whosonfirst/go-writer) URIs. For example:

```
$> wof deprecate \
	-superseded-by-id 1947304165 \
	-superseded-by-reader-uri repo:///usr/local/data/sfomuseum-data-publicart \
	-superseded-by-writer-uri repo:///usr/local/data/sfomuseum-data-publicart \
	1377455275
```

It's a bit cumbersome but the decision was taken, given the potential for many unrelated moving parts, to be explicit rather than clever.

