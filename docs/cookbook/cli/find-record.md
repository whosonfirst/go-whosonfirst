# Find a record and its alternate geometries

Run from the root of this checkout:

```sh
make cli-wof
wof=./bin/wof
record=export/fixtures/no-changes.geojson
```

Given an ID, find the path a record would have in a WOF data repository:

```sh
"$wof" uri -prefix data 39312189
# data/393/121/89/39312189.geojson
```

An ID determines the path **within** a repository, not the repository itself. If you have the document, read `wof:repo` to find out where it belongs:

```sh
"$wof" property -prefix properties \
  -path wof:name -path wof:placetype -path wof:repo "$record"
# LA18 4ED
# postalcode
# whosonfirst-data-postalcode-gb
```

One place can have several geometries. The primary and alternate files share an ID, but the alternate filename includes a label:

```sh
"$wof" uri 101736545 101736545-alt-quattroshapes
# 101/736/545/101736545.geojson
# 101/736/545/101736545-alt-quattroshapes.geojson
```

[Back to the cookbook](../README.md)
