# Find a record and its alternate geometries

Run from the root of this checkout:

```sh
make cli-wof
```

Given an ID, find the path a record would have in a WOF data repository:

```sh
./bin/wof uri -prefix data 101736545
# data/101/736/545/101736545.geojson
```

An ID determines the path **within** a repository, not the repository itself. If you have the document, read `wof:repo` to find out where it belongs:

```sh
./bin/wof property -prefix properties \
  -path wof:name -path wof:placetype -path wof:repo \
  /usr/local/data/whosonfirst-data-admin-ca/data/101/736/545/101736545.geojson
# Montreal
# locality
# whosonfirst-data-admin-ca
```

One place can have several geometries. The primary and alternate files share an ID, but the alternate filename includes a label:

```sh
./bin/wof uri 101736545 101736545-alt-quattroshapes
# 101/736/545/101736545.geojson
# 101/736/545/101736545-alt-quattroshapes.geojson
```

[Back to the cookbook](../README.md)
