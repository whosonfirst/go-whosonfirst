# Deprecate a record

Deprecate a record which should not have been created, such as a duplicate or an error. For a place which has been replaced, [supersede](supersede-record.md) its record instead.

Run from the root of this checkout:

```sh
make cli-wof
```

`deprecate` sets `edtf:deprecated` to today's date and `mz:is_current` to 0. The record is kept. Alternate geometries are not changed.

## Local checkout

The examples use a checkout of [whosonfirst-data-admin-ca](https://github.com/whosonfirst-data/whosonfirst-data-admin-ca) in `/usr/local/data/whosonfirst-data-admin-ca`.

```sh
./bin/wof deprecate /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson

git -C /usr/local/data/whosonfirst-data-admin-ca diff
```

To also point a duplicate at the record to use instead:

```sh
./bin/wof deprecate \
  -superseded-by-id 101736545 \
  -superseded-by-reader-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  -superseded-by-writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

This adds the ID to `wof:superseded_by` and adds the deprecated record's ID to the other record's `wof:supersedes`. (The IDs here only illustrate the flags.) The two `-superseded-by-*` URIs name the repository holding the other record, which may be a different one.

## Pull request

Create a GitHub access token in `/usr/local/data/gh_token` as described in [pull requests](edit-properties.md#set-up). Then:

```sh
./bin/wof deprecate \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  102554351
```

Or, for a duplicate:

```sh
./bin/wof deprecate \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  -superseded-by-id 101736545 \
  102554351
```

The reader and writer for the other record default to `-reader-uri` and `-writer-uri`. If both records are in one repository they are changed in one pull request; otherwise there is one for each repository, and they should be merged together.

To preview these commands, write to STDOUT instead:

```sh
./bin/wof deprecate \
  -reader-uri wof-findingaid:// \
  -writer-uri stdout:// \
  102554351

./bin/wof deprecate \
  -reader-uri wof-findingaid:// \
  -writer-uri stdout:// \
  -superseded-by-id 101736545 \
  102554351
```

[Back to the cookbook](../README.md)
