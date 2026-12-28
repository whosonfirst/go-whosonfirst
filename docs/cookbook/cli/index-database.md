# Index records in a database

Use `wof index sql` or `wof index opensearch` to index records in SQLite, MySQL, PostgreSQL or OpenSearch. Run from the root of this checkout:

```sh
make cli-wof
./bin/wof index sql -spatial-tables -database-uri 'sql://sqlite?dsn=spatial.db' /usr/local/data/whosonfirst-data-admin-ca
```

See the [database documentation](../../DATABASES.md) for table presets, engine limitations, OpenSearch and the related tools.

[Back to the cookbook](../README.md)
