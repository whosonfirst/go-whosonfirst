# Servers

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

This repository includes five server-based command-line tools under [`cmd/`](../cmd/) for exposing Who's On First data, spatial queries, finding aids, and derivative representations over HTTP or gRPC.

| Command | Protocol | Primary function | Related docs |
| --- | --- | --- | --- |
| [`wof-spatial-http-server`](#wof-spatial-http-server) | HTTP | Point-in-polygon, map-tile PIP, and intersects API (plus optional web UI) | [SPATIAL.md](SPATIAL.md) |
| [`wof-spatial-grpc-server`](#wof-spatial-grpc-server) | gRPC | Spatial queries over gRPC | [SPATIAL.md](SPATIAL.md) |
| [`wof-spelunker-httpd`](#wof-spelunker-httpd) | HTTP | Web application and API for browsing, searching, and faceting WOF records | [SPELUNKER.md](SPELUNKER.md) |
| [`wof-derivatives-server`](#wof-derivatives-server) | HTTP | Serves derivative representations (GeoJSON, GeoJSON-LD, SPR, SVG, WKT, NavPlace, select) | [`cmd/wof-derivatives-server`](../cmd/wof-derivatives-server/README.md) |
| [`wof-findingaid-resolverd`](#wof-findingaid-resolverd) | HTTP | Resolves a WOF ID to the repository (`wof:repo`) that contains it | [CONCEPTS.md](CONCEPTS.md#finding-aids) |

---

## `wof-spatial-http-server`

Serves spatial queries over HTTP (using `aaronland/go-http-server`) against any registered `spatial/database.SpatialDatabase` (`rtree://`, `sqlite://`, `pmtiles://` with the `pmtiles` build tag, or `null://`).

* **Endpoints** (rooted at `-path-api`, default `/api`):
  * `POST /api/point-in-polygon` — returns SPR results (or GeoJSON `FeatureCollection` with `format=geojson` / `Accept: application/geo+json` when `-enable-geojson` is set) for records containing a point.
  * `POST /api/point-in-polygon-with-tile` — returns records intersecting a Z/X/Y map tile so clients can perform local PIP without sending exact coordinates.
  * `POST /api/intersects` — returns records intersecting a polygon/geometry.
  * `GET /health/ping` (configurable via `-path-ping`) — health check.
* **Optional web UI**: pass `-enable-www` to expose interactive map demos (Leaflet or Protomaps) under `/debug`.
* **Cross-cutting features**: CORS (`-enable-cors`, `-cors-origin`, `-cors-allow-credentials`), gzip (`-enable-gzip`), HTTP auth (`-authenticator-uri`), and timing logs (`-log-timings`).

```sh
./bin/wof-spatial-http-server \
  -enable-www \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db'
```

---

## `wof-spatial-grpc-server`

Exposes Who's On First spatial queries over gRPC (default `localhost:8082`). It uses the same `spatial/database` URIs, startup `-iterator-uri` indexing, custom placetype options, and `-properties-reader-uri` as `wof-spatial-http-server`.

Pair it with [`wof-spatial-grpc-client`](../cmd/wof-spatial-grpc-client/README.md) or any client generated from the `spatial/grpc` protobuf bindings.

```sh
./bin/wof-spatial-grpc-server \
  -spatial-database-uri 'sqlite://sqlite?dsn=spatial.db'
```

---

## `wof-spelunker-httpd`

Runs the Spelunker web application and query interface against a `spelunker.Spelunker` backend (`database/sql` — SQLite, MySQL, PostgreSQL — or OpenSearch).

* **Functions**: browsing records by ID, searching, listing descendants, inspecting concordances and placetypes, and computing facets.
* **Notes**: Spelunker is read-only; index data ahead of time with `wof index sql -spelunker-tables` or OpenSearch tooling. See [SPELUNKER.md](SPELUNKER.md) for setup and optional Altcha protection flags.

```sh
./bin/wof-spelunker-httpd \
  -spelunker-uri 'sql://sqlite?dsn=ca.db'
```

---

## `wof-derivatives-server`

Serves machine-readable derivative representations of Who's On First records over HTTP (default `http://localhost:8080`). Records are fetched through a `derivatives.Provider` (default `reader://?reader-uri=https://data.whosonfirst.org`).

* **Default routes** (each supports alternate paths via `*-alt` flags):
  * `/id/{id}/geojson` — GeoJSON feature.
  * `/id/{id}/geojsonld` — GeoJSON-LD representation.
  * `/id/{id}/spr` — Standard Places Result (SPR).
  * `/id/{id}/svg` — SVG rendering.
  * `/id/{id}/wkt` — Well-Known Text geometry.
  * `/id/{id}/navplace` — IIIF NavPlace (capped by `-navplace-max-features`, default `10`).
  * `/id/{id}/select` — selected properties.
* **Cross-cutting features**: CORS (`-enable-cors`, `-cors-allowed-origin`) and verbose logging (`-verbose`).

```sh
./bin/wof-derivatives-server \
  -server-uri http://localhost:8080 \
  -provider-uri 'reader://?reader-uri=https://data.whosonfirst.org'
```

---

## `wof-findingaid-resolverd`

Exposes a `findingaid/resolver.Resolver` over HTTP (default `http://localhost:8080`). Clients send a Who's On First ID and receive the name of the repository (`wof:repo`) that stores that record.

This lets remote readers (such as `findingaid://https/...`) locate records across many repositories without distributing the finding aid index itself.

```sh
./bin/wof-findingaid-resolverd \
  -resolver-uri 'sqlite://?dsn=fa.db' \
  -server-uri http://localhost:8080
```
