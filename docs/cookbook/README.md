# Who's On First cookbook

A Who's On First (WOF) record is a GeoJSON Feature. Its geometry tells you where the place is. Its properties tell you what the place is, what it has been called, when it existed and how it relates to other places.

## Command line

Run these recipes from the root of this checkout. The record lookup, relationship and validation examples use a British postal code from the [test fixtures](../../export/fixtures/no-changes.geojson). The extraction and spatial examples use a local WOF data repository.

* [Find a record and its alternate geometries](cli/find-record.md)
* [Find a place's ancestors and successors](cli/ancestors-and-successors.md)
* [Extract current localities for a map or spreadsheet](cli/extract-localities.md)
* [Calculate a label point for a map](cli/label-centroid.md)
* [Validate, format or export a record](cli/validate-format-export.md)
* [Index records in a database](cli/index-database.md)
* [Run point-in-polygon queries](cli/point-in-polygon.md)
* [Find the parent of a point and update a hierarchy](cli/resolve-hierarchy.md)

## Spelunker

* [Run the Spelunker from a Parquet distribution](spelunker/index-parquet-distribution.md)

## Go

The first recipe is a complete program. The others provide functions to use in your own Go module.

* [Read a record in Go](go/read-record.md)
* [Count records by placetype in Go](go/count-placetypes.md)
* [Edit a property without rewriting unchanged records](go/edit-property.md)
