# Create a stub record

Use [`wof create`](../../../wof/create/README.md) to create a new stub Who's On First GeoJSON record. By default it prompts interactively for the minimal required fields and temporal/status defaults, and every field can be overridden with a flag.

## Interactive (to STDOUT)

```sh
./bin/wof create
```

You will be prompted for the required fields, an optional parent ID, and lifecycle defaults:

```text
wof:name: Example Place
wof:placetype: venue
wof:repo: whosonfirst-data-admin-ca
wof:parent_id [-1]:
edtf:inception []:
edtf:cessation [..]:
mz:is_current [1]:
```

Press Enter to accept the default `wof:parent_id` (`-1`), `edtf:inception` (`""` for unknown), `edtf:cessation` (`".."` for ongoing), and `mz:is_current` (`1` for current). On success the exporter assigns `wof:id`, timestamps, and derived properties, writes the formatted GeoJSON to STDOUT, and prints the created ID and relative path to STDERR so STDOUT stays valid GeoJSON:

```text
Created 123456789 (123/456/789/123456789.geojson)
```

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
  -inception 2020-01-01 \
  -cessation .. \
  -is-current 1 \
  -src-geom manual \
  -writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca
```

## Supply an explicit geometry

Use `-geometry` (and optional `-geometry-format`: `geojson`, `wkb`, or `wkt`; defaults to `geojson`) to supply a full geometry from a local file or from STDIN (`-`). When `-geometry` is set it overrides `-latitude` and `-longitude`.

```sh
# GeoJSON geometry from a file
./bin/wof create \
  -name "Example Park" \
  -placetype venue \
  -repo whosonfirst-data-admin-ca \
  -geometry ./park.geojson \
  -writer-uri stdout://

# WKT geometry from STDIN (use -non-interactive or supply flags)
echo 'POINT(-122.4192 37.7793)' | ./bin/wof create \
  -non-interactive \
  -name "San Francisco City Hall" \
  -placetype venue \
  -repo whosonfirst-data-admin-us \
  -geometry - \
  -geometry-format wkt \
  -src-geom manual \
  -writer-uri stdout://
```

In interactive mode, providing an explicit geometry via `-geometry`, `-latitude`, or `-longitude` (without `-src-geom`) prompts for `src:geom` with a default of `unknown`. Prompting is skipped when `-geometry -` is used so STDIN is not consumed before reading the geometry.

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

When spatial resolution runs and `-id` is not specified, `wof create` calls `id.NewId` before creating the stub so the hierarchy strategy has a valid `wof:id`.

In interactive mode, the `wof:parent_id` prompt is skipped when `-spatial-database-uri` is set. If the resolver returns multiple possible hierarchies, `wof create` prints them nested from the ground up (most specific placetype first) and lets you keep all of them (`0`, default) or choose one (`1..N`):

```text
Multiple hierarchies found:
  0: Keep all (default)
  1:
    venue_id=123456789
      neighbourhood_id=85865941 (Civic Center)
        locality_id=85922583 (San Francisco)
          country_id=85633793 (United States)
  2:
    venue_id=123456789
      neighbourhood_id=85865942 (Tenderloin)
        locality_id=85922583 (San Francisco)
          country_id=85633793 (United States)
Select hierarchy [0]:
```

If you select a specific hierarchy, `wof:parent_id` is updated to its most specific positive ancestor and you are prompted whether to add `wof:hierarchy` to `wof:controlled` (default `false`):

```text
Add wof:hierarchy to wof:controlled? [y/N]:
```

If you pass `-parent-id` explicitly, it takes precedence over spatial resolution. See [SPATIAL.md](../../SPATIAL.md) for spatial database URIs and strategies.

## Check the result

Before committing a new record written to a repository, validate it using the path printed to STDERR:

```sh
./bin/wof validate /usr/local/data/whosonfirst-data-admin-ca/data/123/456/789/123456789.geojson
```

See also: [Change a record's parent and hierarchy](reparent-record.md) and [Validate, format or export a record](validate-format-export.md).
