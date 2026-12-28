# Supersede a record

Supersede a record when the place has changed enough to need a new one. The old record keeps the history: `mz:is_current` is set to 0, `edtf:cessation` to today's date and the new ID is added to `wof:superseded_by`. The new record lists the old ID in `wof:supersedes`. Alternate geometries are not superseded.

Run from the root of this checkout:

```sh
make cli-wof
```

There are two cases:

* **Create the replacement.** Without `-superseding-id` the old record is copied and given a new ID from the [Brooklyn Integers](https://brooklynintegers.com/) service, an `edtf:inception` of today and `mz:is_current` of 1. Edit the new record afterwards to make whatever changes prompted it.
* **Use an existing record.** `-superseding-id` names a record which is already there.

Add `-deprecated` to also [deprecate](deprecate-record.md) the old record.

## Local checkout

The examples use a checkout of [whosonfirst-data-admin-ca](https://github.com/whosonfirst-data/whosonfirst-data-admin-ca) in `/usr/local/data/whosonfirst-data-admin-ca`.

To create the replacement:

```sh
./bin/wof supersede \
  -superseding-writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson

git -C /usr/local/data/whosonfirst-data-admin-ca status
```

The new record is an untracked file. To give it a different parent at the same time:

```sh
./bin/wof supersede \
  -superseding-writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  -parent-id 101736545 \
  -parent-reader-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

The new record takes its `wof:parent_id`, `wof:hierarchy` and `wof:country` from the parent. It stays in the same repository as the old one.

To use an existing record:

```sh
./bin/wof supersede \
  -superseding-id 101736545 \
  -superseding-reader-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  -superseding-writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

(The IDs here only illustrate the flags.)

## Pull request

Create a GitHub access token in `/usr/local/data/gh_token` as described in [pull requests](edit-properties.md#set-up). Then create the replacement:

```sh
./bin/wof supersede \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  102554351
```

Or create it with a different parent:

```sh
./bin/wof supersede \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  -parent-id 101736545 \
  102554351
```

Or use an existing record:

```sh
./bin/wof supersede \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  -superseding-id 101736545 \
  102554351
```

The other readers and writers default to `-reader-uri` and `-writer-uri`. Records in the same repository are changed in one pull request. An existing superseding record in another repository gets its own pull request, and the two should be merged together.

A new record can't be read with `wof-findingaid://` until its pull request has been merged and the finding aid updated. To make further changes before then, edit the file on the pull request's branch.

To preview, write to STDOUT instead. Previewing a replacement uses up a new ID, and the real run gets a different one.

```sh
./bin/wof supersede \
  -reader-uri wof-findingaid:// \
  -writer-uri stdout:// \
  102554351
```

[Back to the cookbook](../README.md)
