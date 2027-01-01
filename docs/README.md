# Documentation

| Document | Contents |
| --- | --- |
| [Concepts](CONCEPTS.md) | The ideas behind Who's On First data and this package: records, IDs, URIs, placetypes, hierarchies, dates and more. |
| [Cookbook](cookbook/README.md) | Task-based recipes for the `wof` command line tool and for Go programs. |
| [Databases](DATABASES.md) | Indexing records in SQLite, MySQL, PostgreSQL and OpenSearch, including table presets and related tools. |
| [Graph databases (experimental)](DATABASES.md#graph-databases-experimental) | Querying direct children, hierarchy membership and supersession in memory, SQL and OpenSearch. |
| [Experimental commands](../wof/experimental/README.md) | Explore or validate relationships. Commands may change without notice or guarantees of backwards compatibility between releases. |
| [Git](GIT.md) | Minimizing WOF Git clone sizes today and possible sidecar archive strategies going forward. |
| [House Style](HOUSESTYLE.md) | Coding, layout, error-handling, `wof` command and documentation conventions for this repository. |
| [Iterating](ITERATING.md) | Reading records from directories, files, Git repositories, databases and other sources, including filtering and retries. |
| [Placetypes](PLACETYPES.md) | Structure, roles, and hierarchy graph of Who's On First placetypes, plus implementing custom specifications. |
| [Relationships](RELATIONSHIPS.md) | How parent IDs, hierarchies, membership and supersession describe places and their histories. |
| [Relationship validation](VALIDATING_RELATIONSHIPS.md) | Compare documents with `wof experimental validate-relationships`, interpret findings and review proposed corrections before writing. |
| [Servers](SERVERS.md) | Available HTTP and gRPC server tools (`wof-spatial-*`, `wof-spelunker-httpd`, `wof-derivatives-server`, `wof-findingaid-resolverd`). |
| [Spatial](SPATIAL.md) | Spatial databases, point-in-polygon and intersects queries, hierarchy resolution and the HTTP and gRPC servers. |
| [Spelunker](SPELUNKER.md) | The Spelunker web application for browsing and searching Who's On First records. |
| [Traveling](TRAVELING.md) | Following parent, hierarchy, supersession and descendant relationships between Who's On First records. |
| [Upgrading to v5](UPGRADING_V5.md) | What changed in v5 and how to update your code. |

[Back to the main README](../README.md)
