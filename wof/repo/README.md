## wof repo

Operates on Who's On First repositories.

```
$> wof repo -h
Usage: wof repo [CMD] [OPTIONS]
Valid commands are: re-export
```

### wof repo re-export

Re-exports every record yielded by an iterator using a Who's On First exporter.

```sh
wof repo re-export \
  -iterator-uri repo:// \
  -writer-uri repo:///path/to/repo \
  /path/to/repo
```

By default, alternate geometry records are skipped (`-skip-alt=true`) and records are only written when export produces changes (`-only-if-changed=true`).
