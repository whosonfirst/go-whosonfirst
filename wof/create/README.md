## wof create

Creates a new stub Who's On First record interactively by default, with flag overrides for every field. On success, prints `Created <id> (<rel_path>)` to STDERR so `-writer-uri stdout://` remains valid GeoJSON.

```sh
# Interactive
wof create -writer-uri stdout://

# Non-interactive with flag overrides
wof create \
  -non-interactive \
  -name "Example Place" \
  -placetype venue \
  -repo my-repo \
  -latitude 37.7749 \
  -longitude -122.4194 \
  -inception 2020-01-01 \
  -cessation .. \
  -is-current 1 \
  -writer-uri repo:///usr/local/data/my-repo
```

Use `-geometry` (local file path or `-` for STDIN) with `-geometry-format` (`geojson`, `wkb`, or `wkt`; default `geojson`) to override `-latitude` and `-longitude`. When an explicit geometry is provided interactively (and `-geometry -` is not used), `wof create` prompts for `src:geom` (default `unknown`).

Use `-inception` (default `""`), `-cessation` (default `".."`), and `-is-current` (default `1`) to set or override lifecycle properties.

Use `-parent-id` with `-parent-reader` to inherit `wof:hierarchy` and `wof:country` from an existing parent record, or pass `-spatial-database-uri` (with optional `-strategy`) to resolve them from the stub record's geometry using point-in-polygon queries. When spatial resolution runs without `-id`, `id.NewId` is called first. If multiple hierarchies are returned interactively, they are displayed nested from the ground up so you can keep all of them (default `0`) or pick one and optionally add `wof:hierarchy` to `wof:controlled` (default `false`).
