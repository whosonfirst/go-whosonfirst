# Create a stub record

Use [`wof create`](../../../wof/create/README.md) to create a new stub Who's On First GeoJSON record. By default it prompts interactively for the minimal required fields, and every field can be overridden with a flag.

## Interactive (to STDOUT)

```sh
./bin/wof create
```

You will be prompted for the required fields and an optional parent ID:

```text
wof:name: Example Place
wof:placetype: venue
wof:repo: whosonfirst-data-admin-ca
wof:parent_id [-1]:
```

Press Enter to accept the default `wof:parent_id` of `-1`. The exporter assigns `wof:id`, timestamps, and derived properties and writes the formatted GeoJSON to STDOUT.

## Save into a local repository

When `-writer-uri` uses the `repo://` scheme and `-repo` is omitted, `wof:repo` defaults to the repository directory name:

```sh
./bin/wof create \
  -writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca
```

## Non-interactive with flag overrides

Pass `-non-interactive` in scripts or CI so the command fails with an error instead of hanging on a prompt if a required flag is missing:

```sh
./bin/wof create \
  -non-interactive \
  -name "Example Place" \
  -placetype venue \
  -repo whosonfirst-data-admin-ca \
  -latitude 45.5017 \
  -longitude -73.5673 \
  -writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca
```

## Inherit hierarchy and country from a parent

Provide `-parent-id` together with `-parent-reader` to copy `wof:hierarchy` and `wof:country` from an existing parent record (for example, Montreal `101736545`):

```sh
./bin/wof create \
  -non-interactive \
  -name "Example Venue" \
  -placetype venue \
  -repo whosonfirst-data-admin-ca \
  -parent-id 101736545 \
  -parent-reader repo:///usr/local/data/whosonfirst-data-admin-ca \
  -latitude 45.5017 \
  -longitude -73.5673 \
  -string-property properties.example:tag=demo \
  -writer-uri stdout://
```

You can also pass `-country` explicitly to override the parent's `wof:country`, or `-int-property` and `-float-property` for additional typed properties.

## Resolve parent and hierarchy from a spatial database

Pass `-spatial-database-uri` (and optionally `-strategy`) to resolve `wof:parent_id`, `wof:hierarchy`, and `wof:country` from the stub record's geometry via point-in-polygon queries instead of specifying `-parent-id`:

```sh
./bin/wof create \
  -non-interactive \
  -name "Example Venue" \
  -placetype venue \
  -repo whosonfirst-data-admin-ca \
  -latitude 45.5017 \
  -longitude -73.5673 \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db' \
  -strategy 'whosonfirst://' \
  -writer-uri stdout://
```

In interactive mode, the `wof:parent_id` prompt is skipped when `-spatial-database-uri` is set. If you pass `-parent-id` explicitly, it takes precedence over spatial resolution. See [SPATIAL.md](../../SPATIAL.md) for spatial database URIs and strategies.

## Check the result

Before committing a new record written to a repository, validate it:

```sh
./bin/wof validate /usr/local/data/whosonfirst-data-admin-ca/data/PATH/TO/ID.geojson
```

See also: [Change a record's parent and hierarchy](reparent-record.md) and [Validate, format or export a record](validate-format-export.md).
