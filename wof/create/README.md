## wof create

Creates a new stub Who's On First record interactively by default, with flag overrides for every field.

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
  -writer-uri repo:///usr/local/data/my-repo
```

Use `-parent-id` with `-parent-reader` to inherit `wof:hierarchy` and `wof:country` from an existing parent record, or pass `-spatial-database-uri` (with optional `-strategy`) to resolve them from the stub record's geometry using point-in-polygon queries.
