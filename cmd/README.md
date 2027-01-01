# cmd

Command-line tools and WebAssembly entry points for working with Who's On First records.

Use [`wof validate`](wof/README.md#wof-validate) to check individual documents. To compare related documents, use [`wof experimental validate-relationships`](../docs/VALIDATING_RELATIONSHIPS.md). To browse the same relationships interactively, use [`wof experimental graph`](../wof/experimental/README.md#wof-experimental-graph). Both experimental commands are part of `wof`, not separate executables.

| Command | Description |
| --- | --- |
| [`wof`](wof/README.md) | Kitchen-sink command line application for working with Who's On First documents. |
| [`wof-concordances-keys`](wof-concordances-keys/README.md) | Lists the distinct external identifier namespaces used in Who's On First concordances. |
| [`wof-derivatives-server`](wof-derivatives-server/README.md) | Serves derivative representations of Who's On First records over HTTP. |
| [`wof-edit-wasm`](wof-edit-wasm/README.md) | Registers JavaScript functions for preparing, formatting, and validating records and looking up placetypes in the wof editor. |
| [`wof-edtf-find-invalid`](wof-edtf-find-invalid/README.md) | Scans Who's On First records for invalid Extended Date/Time Format properties. |
| [`wof-edtf-update-unknown-uncertain`](wof-edtf-update-unknown-uncertain/README.md) | Updates legacy open and unknown Extended Date/Time Format values and writes changed records to a configured writer. |
| [`wof-export-wasi`](wof-export-wasi/README.md) | WASI module for preparing Who's On First records. |
| [`wof-findingaid-create-dynamodb-import`](wof-findingaid-create-dynamodb-import/README.md) | Converts finding aid archives into data for DynamoDB import. |
| [`wof-findingaid-create-dynamodb-tables`](wof-findingaid-create-dynamodb-tables/README.md) | Creates the DynamoDB tables used by the Who's On First finding aid. |
| [`wof-findingaid-csv2docstore`](wof-findingaid-csv2docstore/README.md) | Loads archived finding aid CSV data into a Go Cloud document store. |
| [`wof-findingaid-csv2sql`](wof-findingaid-csv2sql/README.md) | Loads archived finding aid CSV data into a SQL database. |
| [`wof-findingaid-resolverd`](wof-findingaid-resolverd/README.md) | Exposes a Who's On First finding aid resolver over HTTP. |
| [`wof-format-wasi`](wof-format-wasi/README.md) | WASI module for the Who's On First GeoJSON formatter. |
| [`wof-format-wasm`](wof-format-wasm/README.md) | Registers the Who's On First GeoJSON formatter as a JavaScript function. |
| [`wof-names-parse`](wof-names-parse/README.md) | Parses Who's On First name language tags. |
| [`wof-opensearch-create-index`](wof-opensearch-create-index/README.md) | Creates an OpenSearch index. |
| [`wof-opensearch-delete-index`](wof-opensearch-delete-index/README.md) | Deletes an OpenSearch index. |
| [`wof-opensearch-get-mapping`](wof-opensearch-get-mapping/README.md) | Retrieves the field mapping for an OpenSearch index. |
| [`wof-opensearch-indices-stats`](wof-opensearch-indices-stats/README.md) | Retrieves OpenSearch index statistics. |
| [`wof-opensearch-list-indices`](wof-opensearch-list-indices/README.md) | Lists OpenSearch indexes. |
| [`wof-opensearch-put-mapping`](wof-opensearch-put-mapping/README.md) | Updates the field mapping for an OpenSearch index. |
| [`wof-opensearch-put-settings`](wof-opensearch-put-settings/README.md) | Updates the settings for an OpenSearch index. |
| [`wof-opensearch-query`](wof-opensearch-query/README.md) | Submits a search query to OpenSearch and prints the response. |
| [`wof-opensearch-sign-request`](wof-opensearch-sign-request/README.md) | Signs an OpenSearch HTTP request using AWS credentials. |
| [`wof-parquet-find`](wof-parquet-find/README.md) | Finds a Who's On First record by ID in a Parquet file. |
| [`wof-placetypes-compile-spec`](wof-placetypes-compile-spec/README.md) | Compiles placetype definitions, resolving parent names to IDs and preserving optional concordances. |
| [`wof-placetypes-render-spec`](wof-placetypes-render-spec/README.md) | Renders the placetype specification as a graph. |
| [`wof-placetypes-wasi`](wof-placetypes-wasi/README.md) | WASI module for listing and validating placetypes and following their relationships. |
| [`wof-placetypes-wasm`](wof-placetypes-wasm/README.md) | Registers JavaScript functions for listing and validating placetypes and following their relationships. |
| [`wof-properties-index`](wof-properties-index/README.md) | Scans Who's On First records and creates missing property definition files. |
| [`wof-properties-report`](wof-properties-report/README.md) | Generates a CSV report of Who's On First property definitions. |
| [`wof-spatial-grpc-client`](wof-spatial-grpc-client/README.md) | Queries a Who's On First spatial gRPC service from the command line. |
| [`wof-spatial-grpc-server`](wof-spatial-grpc-server/README.md) | Serves Who's On First spatial queries over gRPC. |
| [`wof-spatial-http-server`](wof-spatial-http-server/README.md) | Serves the Who's On First spatial HTTP API and web interface. |
| [`wof-spelunker-httpd`](../docs/SPELUNKER.md#wof-spelunker-httpd) | Runs the Spelunker web application. |
| [`wof-spr-as-geojson`](wof-spr-as-geojson/README.md) | Reads features referenced by a standard places response and outputs a GeoJSON FeatureCollection. |
| [`wof-sql-create`](wof-sql-create/README.md) | Creates SQL tables for Who's On First data. |
| [`wof-sql-prune`](wof-sql-prune/README.md) | Removes selected Who's On First records from SQL tables. |
| [`wof-tippecanoe-features`](wof-tippecanoe-features/README.md) | Writes Who's On First records as input for tippecanoe. |
| [`wof-validate-wasi`](wof-validate-wasi/README.md) | WASI module for the Who's On First record validator. |
| [`wof-validate-wasm`](wof-validate-wasm/README.md) | Registers the Who's On First record validator as a JavaScript function. |
| [`wof-wasi`](wof-wasi/README.md) | WASI module with all of the export, format, placetypes and validate functions. |
