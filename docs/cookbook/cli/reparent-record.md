# Change a record's parent and hierarchy

A record's `wof:parent_id` names the place directly containing it, and `wof:hierarchy` lists all its ancestors.

Run from the root of this checkout:

```sh
make cli-wof
```

## Choose the parent yourself

`rebuild-hierarchy -assign-parent` sets `wof:parent_id` to the `-parent-id` value, replaces `wof:hierarchy` using the parent's hierarchies and copies the parent's `wof:country`, if it has one. It does not check that the parent contains the record. These examples move Montreal-Trudeau Airport (`102554351`) from Dorval to Montreal (`101736545`).

In a checkout of [whosonfirst-data-admin-ca](https://github.com/whosonfirst-data/whosonfirst-data-admin-ca) in `/usr/local/data/whosonfirst-data-admin-ca`:

```sh
./bin/wof rebuild-hierarchy \
  -iterator-uri file:// \
  -writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  -parent-reader-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  -parent-id 101736545 \
  -assign-parent \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson

git -C /usr/local/data/whosonfirst-data-admin-ca diff
```

The parent may be in another repository. In that case point `-parent-reader-uri` at that checkout, or use `wof-findingaid://` to read it from GitHub.

As a pull request, after creating a GitHub access token in `/usr/local/data/gh_token` as described in [pull requests](edit-properties.md#set-up):

```sh
./bin/wof rebuild-hierarchy \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  -parent-reader-uri wof-findingaid:// \
  -parent-id 101736545 \
  -assign-parent \
  102554351
```

To preview, write to STDOUT instead:

```sh
./bin/wof rebuild-hierarchy \
  -reader-uri wof-findingaid:// \
  -writer-uri stdout:// \
  -parent-reader-uri wof-findingaid:// \
  -parent-id 101736545 \
  -assign-parent \
  102554351
```

If a parent's own hierarchy has changed, leave out `-assign-parent` and `-parent-id` to rebuild a record's hierarchy from its current parent.

## Find the parent from the geometry

`repip` chooses the parent and hierarchy with a point-in-polygon query. Build a spatial database, `spatial.db`, first, as described in [resolve a hierarchy](resolve-hierarchy.md). Then, in a local checkout:

```sh
./bin/wof repip -stdout=false -export \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

As a pull request:

```sh
./bin/wof repip \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  102554351
```

The record is read from GitHub but the candidate parents come from your database, so make sure it is up to date.

Neither command moves a record to another repository. If the new parent is in a different country, check whether the record belongs somewhere else.

[Back to the cookbook](../README.md)
