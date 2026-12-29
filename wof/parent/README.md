## wof parent

Operates on parent/child relationships between Who's On First records.

```
$> wof parent -h
Usage: wof parent [CMD] [OPTIONS]
Valid commands are: propagate
```

### wof parent propagate

Propagates `wof:parent_id`, `wof:hierarchy`, `wof:country` and optionally `geometry` and `wof:controlled` from a parent record to one or more records in the given iterator sources, and (by default) continues propagating hierarchy and country updates down to their descendants.

```
$> wof parent propagate -h
Propagate parent ID, hierarchy, country and optionally geometry and wof:controlled to one or more Who's On First records and their descendants.
Usage:
	wof parent propagate [options] iterator-source(N) iterator-source(N)
Valid options are:
  -controlled
    	Propagate the parent record's wof:controlled property to the direct target records (not to deeper descendants).
  -descendant-controlled
    	Also propagate the parent record's wof:controlled property to descendant records.
  -descendant-geometry
    	Also propagate the parent record's geometry to descendant records (warning: overwrites each descendant's own shape).
  -descendant-query value
    	One or more {PATH}={REGEXP} parameters for filtering descendant records (warning: skipping an intermediate descendant also stops propagation to its children).
  -descendant-query-mode string
    	Specify how descendant query filtering should be evaluated. Valid modes are: ALL, ANY (default "ALL")
  -descendants
    	Continue propagating hierarchy and country updates down to descendant records. (default true)
  -exporter-uri string
    	A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI. (default "whosonfirst://")
  -geometry
    	Propagate the parent record's geometry to the direct target records (not to deeper descendants).
  -iterator-uri string
    	A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. (default "repo://")
  -parent-id int
    	The Who's On First ID of the parent record to propagate from.
  -parent-reader string
    	A valid whosonfirst/go-reader/v2.Reader URI used to load the parent record. (default "https://data.whosonfirst.org")
  -query value
    	One or more {PATH}={REGEXP} parameters for filtering direct target records (does not filter descendants).
  -query-mode string
    	Specify how query filtering should be evaluated. Valid modes are: ALL, ANY (default "ALL")
  -reader-uri string
    	An optional whosonfirst/go-reader/v2.Reader URI. If set, records are named by ID or URI and read with this instead of -iterator-uri.
  -verbose
    	Enable verbose (debug) logging.
  -writer-uri value
    	One or more whosonfirst/go-writer/v3.Writer URIs (defaults to "null://"). Supports a single URI, a "{repo}" template (for example "repo:///path/to/{repo}"), or repeatable "{repo}={URI}" pairs. Multi-repo routing assumes local-only writers for now.
```

### Multi-repo writers (local only)

When propagating across records that live in multiple repositories (for example, parent in repo A, Wave 0 targets in repo B, and descendants in repo C), `-writer-uri` supports two routing forms. For the time being, multi-repo routing assumes **local-only writers** (such as `repo://` or `fs://`) and routes each record using its `wof:repo` property:

* **`{repo}` template**:

  ```sh
  wof parent propagate \
    -parent-reader repo:///usr/local/data/repo-a \
    -parent-id 123 \
    -iterator-uri repo:// \
    -query properties.wof:repo=sfomuseum-data-collection \
    -writer-uri 'repo:///usr/local/data/{repo}' \
    /usr/local/data/sfomuseum-data-collection \
    /usr/local/data/sfomuseum-data-media-collection
  ```

* **Repeatable `repo=URI` pairs**:

  ```sh
  wof parent propagate \
    -parent-reader repo:///mnt/a/repo-a \
    -parent-id 123 \
    -iterator-uri repo:// \
    -query properties.wof:repo=repo-b \
    -writer-uri repo-b=repo:///mnt/b/custom-b \
    -writer-uri repo-c=repo:///mnt/c/custom-c \
    /mnt/b/custom-b \
    /mnt/c/custom-c
  ```

### Caveats for descendant flags

* **`-descendant-geometry`**: By default, geometry is only copied to direct target records matched in Wave 0. Enabling `-descendant-geometry` overwrites every descendant's own shape with the parent record's geometry.
* **`-descendant-controlled`**: By default, `wof:controlled` is only copied to direct target records when `-controlled` is set. Enabling `-descendant-controlled` copies the parent's `wof:controlled` list to every descendant record as well.
* **`-descendant-query` / `-descendant-query-mode`**: Skipping an intermediate descendant also stops propagation to any records beneath it that only reference it.
