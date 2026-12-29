## wof clone

Clones a Who's On First record into a new record, optionally applying properties and linking `wof:supersedes` / `wof:superseded_by`.

```sh
wof clone -reader-uri repo:///path/to/repo -id 1234 -supersedes -string-property properties.wof:name="New Name"
```
