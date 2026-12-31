## wof merge

Updates existing Who's On First records with data from external files.

```
$> wof merge -h
Usage: wof merge [CMD] [OPTIONS]
Valid commands are: csv, featurecollection
```

### wof merge csv

```sh
wof merge csv -reader-uri repo:///path/to/repo -int-field sfo:level updates.csv
```

### wof merge featurecollection

```sh
wof merge featurecollection -reader-uri repo:///path/to/repo -path geometry -path properties.wof:name updates.geojson
```
