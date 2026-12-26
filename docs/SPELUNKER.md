# Spelunker

The Spelunker is a web application, and a common Go interface, for querying (or "spelunking") an index of Who's On First data.

![](../spelunker/docs/images/wof-spelunker-montreal.png)

It is made up of these parts:

| Path | Description |
| --- | --- |
| [`spelunker`](../spelunker/) | The `Spelunker` interface, filters and facets. |
| [`spelunker/sql`](../spelunker/sql/) | `Spelunker` implementation for `database/sql` databases. |
| [`spelunker/opensearch`](../spelunker/opensearch/) | `Spelunker` implementation for OpenSearch. |
| [`spelunker/http`](../spelunker/http/) | The web and API handlers, templates and static assets. |
| [`app/spelunker/httpd/server`](../app/spelunker/httpd/server/) | The web application. |
| [`cmd/wof-spelunker-httpd`](../cmd/wof-spelunker-httpd/) | The command line tool which runs the web application. |

## Quick start

Build the tools:

```
$> make cli-wof cli-spelunker
```

No build tags are required. SQLite, MySQL, PostgreSQL and OpenSearch support are built in.

Index the Who's On First data for Canada, reading it directly from the [whosonfirst-data-admin-ca](https://github.com/whosonfirst-data/whosonfirst-data-admin-ca) repository, in to a SQLite database named `ca.db`:

```
$> ./bin/wof index sql \
	-spelunker-tables \
	-database-uri 'sql://sqlite?dsn=ca.db' \
	-iterator-uri git:///tmp \
	https://github.com/whosonfirst-data/whosonfirst-data-admin-ca
```

Then start the web application:

```
$> ./bin/wof-spelunker-httpd -spelunker-uri 'sql://sqlite?dsn=ca.db'
```

Point your web browser at `http://localhost:8080` and happy spelunking.

## wof-spelunker-httpd

```
$> ./bin/wof-spelunker-httpd -h
Start the Spelunker web application.
Usage:
	./bin/wof-spelunker-httpd [options]
Valid options are:
  -altcha-secret-uri string
    	A valid gocloud.dev/runtimevar URI. It is used to derive the ?secret= parameter of -altcha-uri if its value is {secret}.
  -altcha-session-secret-uri string
    	A valid gocloud.dev/runtimevar URI. It is used to derive the ?session-secret= parameter of -altcha-uri if its value is {session-secret}.
  -altcha-uri string
    	A valid aaronland/go-http/v5/altcha.Gate URI. Use altcha:// to require a proof-of-work session for record, search and listing pages, or debug:// to do so with random secrets for local development. It may contain secrets so prefer the SPELUNKER_ALTCHA_URI environment variable. (default "null://")
  -authenticator-uri string
    	A valid aaronland/go-http/v5/auth.Authenticator URI. This is future-facing work and can be ignored for now. (default "null://")
  -map-provider string
    	Valid options are: leaflet, protomaps (default "leaflet")
  -map-tile-uri string
    	A valid Leaflet tile layer URI. See documentation for special-case (interpolated tile) URIs. (default "https://tile.openstreetmap.org/{z}/{x}/{y}.png")
  -protomaps-max-data-zoom int
    	The maximum zoom (tile) level for data in a PMTiles database (default 15)
  -protomaps-theme string
    	A valid Protomaps theme label. (default "white")
  -root-url string
    	The root URL for all public-facing URLs and links. If empty then the value of the -server-uri flag will be used.
  -server-uri string
    	A valid `aaronland/go-http/v5/server.Server URI. (default "http://localhost:8080")
  -spelunker-uri string
    	A URI in the form of '{SPELUNKER_SCHEME}://{IMPLEMENTATION_DETAILS}' referencing the underlying Spelunker database. For example: sql://sqlite?dsn=spelunker.db (default "null://")
  -verbose
    	Enable verbose (debug) logging.
```

Flags can also be set with environment variables prefixed with `SPELUNKER_`, for example `SPELUNKER_SPELUNKER_URI` for `-spelunker-uri` and `SPELUNKER_SERVER_URI` for `-server-uri`.

The default `-spelunker-uri`, `null://`, is a placeholder with no data so you will want to change it.

### Things the web application does not do

* Edit records.
* Query spatial data. That is handled separately by the [`spatial`](SPATIAL.md) package.
* Provide authentication or authorization.
* List or browse tags. Neither database implementation supports that yet, though results from SQL databases can be [filtered by tag](#filters-and-facets).

### ALTCHA

To make visitors solve an [ALTCHA](https://altcha.org) proof-of-work challenge before they can use the expensive parts of the Spelunker, set `-altcha-uri`:

```
$> export SPELUNKER_ALTCHA_URI='altcha://?audience=spelunker&secret={SECRET}&session-secret={SESSION_SECRET}'
$> ./bin/wof-spelunker-httpd -spelunker-uri {SPELUNKER_URI}
```

The two secrets must be different and at least 32 characters long. Add `&secure=false` when serving over plain HTTP. All the parameters are described in the documentation for the `altcha` package in [aaronland/go-http](https://github.com/aaronland/go-http).

To keep the secrets out of the URI, use the literal values `{secret}` and `{session-secret}` and provide [gocloud.dev/runtimevar](https://gocloud.dev/howto/runtimevar/) URIs to read them from. Leading and trailing whitespace is removed from the values.

```
$> ./bin/wof-spelunker-httpd \
	-altcha-uri 'altcha://?audience=spelunker&secret={secret}&session-secret={session-secret}' \
	-altcha-secret-uri file:///path/to/secret \
	-altcha-session-secret-uri file:///path/to/session-secret \
	-spelunker-uri {SPELUNKER_URI}
```

For local development, `-altcha-uri debug://` generates random secrets and allows plain HTTP.

A session is required for:

* Record pages (`/id/{id}`) and their descendants.
* Search, recent, Null Island, placetype and concordance results.
* The `/facets` endpoints for those results.

The home and about pages, the lists of placetypes and concordances, static files, maps and the other [endpoints for machines](#endpoints-for-machines) do not require one. That means individual records can still be fetched without solving a challenge, for example as GeoJSON.

Things to be aware of:

* Search engines can not solve the challenge, so they will not be able to index gated pages.
* Gated responses are marked `Cache-Control: private`, so shared caches such as CDNs will not store them.
* Every server behind a load balancer needs the same secrets. Each one counts `rate-limit` requests separately.

## Databases

The Spelunker is database agnostic: it works with implementations of the [`Spelunker` interface](#the-spelunker-interface), chosen by the scheme of the `-spelunker-uri` flag. There are two built-in implementations.

For more about indexing records, including which tables are created, see [database](DATABASES.md).

### database/sql

```
sql://{DATABASE_ENGINE}?dsn={DATABASE_ENGINE_DSN}
```

Where `{DATABASE_ENGINE}` is `sqlite`, `mysql` or `postgres` and `{DATABASE_ENGINE_DSN}` is a driver-specific string for connecting to that database.

SQLite is the most used and tested engine. MySQL support should be considered experimental. The PostgreSQL driver is included but `wof index sql -spelunker-tables` does not support PostgreSQL, which has no `search` table.

Index records with [`wof index sql -spelunker-tables`](../wof/index/).

Indexing does not change the structure of existing tables. To speed up descendant queries in an SQLite or PostgreSQL database created by an earlier release, add this index:

```sql
CREATE INDEX ancestors_by_ancestor_id ON ancestors (ancestor_id, id);
```

In MySQL use `ALTER TABLE ancestors ADD KEY ancestors_by_ancestor_id (ancestor_id, id);`. SQLite databases created by an earlier release also need to be rebuilt to get faster indexing of the `search` table.

Full-text search behaves differently depending on the engine. SQLite matches every term, and the words of a punctuated term (for example `stratford-upon-avon`) must be adjacent. MySQL matches every word in any order but, with its default settings, ignores stopwords and words shorter than three characters unless they end in `*`.

### OpenSearch

```
opensearch://?client-uri={CLIENT_URI}&reader-uri={READER_URI}&cache-uri={CACHE_URI}
```

The value of each parameter must be URL-escaped.

| Parameter | Required | Description |
| --- | --- | --- |
| `client-uri` | yes | How to connect to OpenSearch, in the form of `opensearch://{HOST}:{PORT}/{INDEX}?{PARAMETERS}`. See [client URIs](DATABASES.md#client-uris) for the parameters. |
| `reader-uri` | no | Where to read complete records from. |
| `cache-uri` | no | A [go-cache](https://github.com/whosonfirst/go-cache) URI used to cache records read from the reader, for example `ristretto://` (in memory). Use `null://`, or omit it, to disable caching. |

Index records with [`wof index opensearch`](../wof/index/). The `-client-uri` flag of that tool takes the same value as the `client-uri` parameter, not escaped.

#### reader-uri

Records are not indexed in their entirety in OpenSearch (notably their geometries are excluded, to limit the size of the index) so complete records are read using a [go-reader](https://github.com/whosonfirst/go-reader) URI. If `reader-uri` is absent records are read from the relevant `whosonfirst-data` repository on GitHub. Other examples, shown here before URL-escaping:

| Source | URI |
| --- | --- |
| A repository on disk | `repo:///path/to/whosonfirst-data-repository` |
| data.whosonfirst.org | `https://data.whosonfirst.org` |
| A GitHub repository ([go-reader-github](https://github.com/whosonfirst/go-reader-github)) | `github://whosonfirst-data/whosonfirst-data-admin-us?branch=master&prefix=data` |
| GitHub, deriving the repository using a finding aid ([go-reader-findingaid](https://github.com/whosonfirst/go-reader-findingaid)) | `findingaid://https/data.whosonfirst.org/findingaid?template=https://raw.githubusercontent.com/whosonfirst-data/{repo}/master/data/` |

#### Running OpenSearch locally

Start an instance with [Docker](https://www.docker.com/), choosing your own password:

```
$> docker run -it \
	-p 9200:9200 \
	-p 9600:9600 \
	-e "discovery.type=single-node" \
	-e "OPENSEARCH_INITIAL_ADMIN_PASSWORD={PASSWORD}" \
	opensearchproject/opensearch:latest
```

Index some data:

```
$> ./bin/wof index opensearch \
	-create-index \
	-client-uri 'opensearch://localhost:9200/spelunker?username=admin&password={PASSWORD}&require-tls=true&insecure=true' \
	/usr/local/data/whosonfirst-data-admin-ca
```

Start the web application (`{PASSWORD}` must be escaped twice if it contains characters which are special in URLs):

```
$> ./bin/wof-spelunker-httpd \
	-spelunker-uri 'opensearch://?client-uri=opensearch%3A%2F%2Flocalhost%3A9200%2Fspelunker%3Fusername%3Dadmin%26password%3D{PASSWORD}%26require-tls%3Dtrue%26insecure%3Dtrue&cache-uri=ristretto%3A%2F%2F&reader-uri=https%3A%2F%2Fdata.whosonfirst.org'
```

## Maps

Maps are configured with the `-map-provider`, `-map-tile-uri`, `-protomaps-theme` and `-protomaps-max-data-zoom` flags, using the [aaronland/go-http](https://github.com/aaronland/go-http) `maps` package.

### Raster tiles

By default maps are drawn with [Leaflet](https://leafletjs.com/) using raster tiles from [OpenStreetMap](https://www.openstreetmap.org/). To use other raster tiles pass their "ZXY" tile URL in the `-map-tile-uri` flag.

### Protomaps tiles

To render base maps from [PMTiles](https://docs.protomaps.com/pmtiles/) data set `-map-provider` to `protomaps` and `-map-tile-uri` to one of:

* `api://{PROTOMAPS_API_KEY}` to use the [Protomaps API](https://protomaps.com/api).
* `file:///path/to/local.pmtiles` to serve a local PMTiles database.

## Endpoints

### Filters and facets

The pages which list records, and their facet endpoints, can be filtered with these query parameters:

| Parameter | Value | Facet |
| --- | --- | --- |
| `placetype` | A placetype name. | yes |
| `country` | A two-letter country code. | yes |
| `iscurrent` | `-1`, `0` or `1`. | yes |
| `isdeprecated` | `-1`, `0` or `1`. | yes |
| `tag` | A value of the `wof:tags` property. | no |

The endpoints ending in `/facets` require a `facet` parameter naming one of the facets above, and return JSON.

Filtering by tag only works with SQL databases; OpenSearch ignores the `tag` parameter. In a SQL database it searches the records in the `geojson` table, so it is slower than the other filters.

### Endpoints for humans

#### /

![](../spelunker/docs/images/wof-spelunker-index.png)

The landing page, for example `http://localhost:8080/`.

#### /about

![](../spelunker/docs/images/wof-spelunker-about.png)

The "about" page.

#### /concordances

![](../spelunker/docs/images/wof-spelunker-concordances.png)

All the concordances in the index.

#### /concordances/{namespace}

![](../spelunker/docs/images/wof-spelunker-concordance-ns.png)

Records with a concordance in a namespace, for example `http://localhost:8080/concordances/wd`.

#### /concordances/{namespace}:{predicate}

![](../spelunker/docs/images/wof-spelunker-concordance-ns-pred.png)

![](../spelunker/docs/images/wof-spelunker-concordance-ns-pred-2.png)

Records with a concordance matching a namespace and predicate, for example `http://localhost:8080/concordances/wd:id`. `*` is a wildcard: `http://localhost:8080/concordances/*:id`.

#### /concordances/{namespace}:{predicate}={value}

![](../spelunker/docs/images/wof-spelunker-concordance-ns-pred-value.png)

Records with a specific concordance, for example `http://localhost:8080/concordances/wd:id=Q340`.

#### /id/{id}

![](../spelunker/docs/images/wof-spelunker-id.png)

A specific record, for example `http://localhost:8080/id/101736545`.

#### /id/{id}/descendants

![](../spelunker/docs/images/wof-spelunker-descendants.png)

The descendants of a record, for example `http://localhost:8080/id/85633041/descendants`.

#### /nullisland

![](../spelunker/docs/images/wof-spelunker-null.png)

Records "visiting" Null Island (with coordinates of "0.0, 0.0").

#### /placetypes

![](../spelunker/docs/images/wof-spelunker-placetypes.png)

All the placetypes in the index.

#### /placetypes/{placetype}

![](../spelunker/docs/images/wof-spelunker-placetype.png)

Records with a placetype, for example `http://localhost:8080/placetypes/campus`.

#### /recent/{duration}

![](../spelunker/docs/images/wof-spelunker-recent.png)

Records updated within an [ISO 8601 duration](https://en.wikipedia.org/wiki/ISO_8601#Durations), for example `http://localhost:8080/recent/P90D`. `/recent` covers the last 30 days.

#### /search

![](../spelunker/docs/images/wof-spelunker-search.png)

Search for records, for example `http://localhost:8080/search?q=Montreal`.

### Endpoints for machines

Except for the facet and finding aid endpoints, the `/id/{id}/{format}` endpoints below are also available as `/{format}/{id}`, for example `/geojson/101736545`. The `{id}` may also be a relative path, including that of an alternate geometry, for example `/geojson/101/736/545/101736545.geojson`.

#### /concordances/{concordance}/facets?facet={FACET}

![](../spelunker/docs/images/wof-spelunker-concordance-ns-facets.png)

![](../spelunker/docs/images/wof-spelunker-concordance-ns-pred-facets.png)

Facets for records matching a concordance, where `{concordance}` is any of the three forms above, for example `http://localhost:8080/concordances/wd:id/facets?facet=placetype`.

#### /findingaid/{id}

![](../spelunker/docs/images/wof-spelunker-findingiaid.png)

The `wof:repo` value of a record, for example `http://localhost:8080/findingaid/101736545`.

#### /id/{id}/descendants/facets?facet={FACET}

![](../spelunker/docs/images/wof-spelunker-descendants-facets.png)

For example `http://localhost:8080/id/85682113/descendants/facets?facet=placetype`.

#### /id/{id}/geojson

![](../spelunker/docs/images/wof-spelunker-geojson.png)

The record as a GeoJSON Feature, for example `http://localhost:8080/id/101736545/geojson`.

#### /id/{id}/geojsonld

![](../spelunker/docs/images/wof-spelunker-geojsonld.png)

The record as GeoJSON-LD, for example `http://localhost:8080/id/101736545/geojsonld`.

#### /id/{id}/navplace

![](../spelunker/docs/images/wof-spelunker-navplace.png)

The record as IIIF "navPlace" data, for example `http://localhost:8080/id/101736545/navplace`. To include up to 10 records use the `id` parameter: `http://localhost:8080/navplace/?id=101736545,102527513`.

#### /id/{id}/select?select={PATH}

![](../spelunker/docs/images/wof-spelunker-select.png)

Selected properties of a record. `{PATH}` is a [GJSON path](https://github.com/tidwall/gjson/blob/master/SYNTAX.md) starting with `properties.`, for example `http://localhost:8080/id/101736545/select?select=properties.name:eng_x_colloquial`.

#### /id/{id}/spr

![](../spelunker/docs/images/wof-spelunker-spr.png)

The record as a [Standard Places Result](CONCEPTS.md#standard-places-results) (SPR), for example `http://localhost:8080/id/101736545/spr`.

#### /id/{id}/svg

![](../spelunker/docs/images/wof-spelunker-svg.png)

The record's geometry as SVG, for example `http://localhost:8080/id/101736545/svg`.

#### /id/{id}/wkt

![](../spelunker/docs/images/wof-spelunker-wkt.png)

The record's geometry as "well-known text" (WKT), for example `http://localhost:8080/id/101736545/wkt`.

#### /nullisland/facets?facet={FACET}

![](../spelunker/docs/images/wof-spelunker-null-facets.png)

For example `http://localhost:8080/nullisland/facets?facet=country`.

#### /placetypes/{placetype}/facets?facet={FACET}

![](../spelunker/docs/images/wof-spelunker-placetype-facets.png)

For example `http://localhost:8080/placetypes/locality/facets?facet=iscurrent`.

#### /recent/{duration}/facets?facet={FACET}

![](../spelunker/docs/images/wof-spelunker-recent-facets.png)

For example `http://localhost:8080/recent/P90D/facets?facet=iscurrent`.

#### /search/facets?q={QUERY}&facet={FACET}

![](../spelunker/docs/images/wof-spelunker-search-facets.png)

For example `http://localhost:8080/search/facets?q=Vancouver&facet=iscurrent`.

## Using the Go packages

The API documentation is at [pkg.go.dev](https://pkg.go.dev/github.com/whosonfirst/go-whosonfirst/v5/spelunker).

### The Spelunker interface

[`spelunker.Spelunker`](../spelunker/spelunker.go) is an interface for reading and querying Who's On First style data from an "index" (a database or queryable datafile).

| Records | Methods |
| --- | --- |
| By ID | `GetRecordForId`, `GetSPRForId`, `GetFeatureForId` |
| Descendants | `GetDescendants`, `GetDescendantsFaceted`, `CountDescendants` |
| Search | `Search`, `SearchFaceted` |
| Recently updated | `GetRecent`, `GetRecentFaceted` |
| Placetypes | `GetPlacetypes`, `HasPlacetype`, `HasPlacetypeFaceted` |
| Alternate placetypes (OpenSearch only) | `GetAlternatePlacetypes`, `HasAlternatePlacetype`, `HasAlternatePlacetypeFaceted` |
| Concordances | `GetConcordances`, `HasConcordance`, `HasConcordanceFaceted` |
| Tags (not yet implemented) | `GetTags`, `HasTag`, `HasTagFaceted` |
| Null Island | `VisitingNullIsland`, `VisitingNullIslandFaceted` |

Most of the methods which return more than one record return [Standard Places Results](CONCEPTS.md#standard-places-results).

Instances are created from a URI, importing the implementation you want to use. The `database/sql` implementation also needs a driver:

```
import (
	"context"

	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spelunker/sql"
	_ "modernc.org/sqlite"
)

sp, err := spelunker.NewSpelunker(context.Background(), "sql://sqlite?dsn=example.db")
```

The OpenSearch implementation is registered by importing `github.com/whosonfirst/go-whosonfirst/v5/spelunker/opensearch`.

### Implementing a custom database

1. Write a package implementing the `Spelunker` interface and call `spelunker.RegisterSpelunker` in its `init` function. For a "starter" example see [`NullSpelunker`](../spelunker/spelunker_null.go).
2. Write your own version of [`cmd/wof-spelunker-httpd`](../cmd/wof-spelunker-httpd/) which imports your package. The application code lives in [`app`](../app/spelunker/) so there is very little to write:

```
import (
	"context"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/app/spelunker/httpd/server"
	_ "github.com/YOUR-ORG/spelunker-CUSTOM_DB"
)

func main() {

	ctx := context.Background()
	err := server.Run(ctx)

	if err != nil {
		log.Fatal(err)
	}
}
```

## Motivation

This is a refactoring of the [whosonfirst-www-spelunker](https://github.com/whosonfirst/whosonfirst-www-spelunker), [go-whosonfirst-browser](https://github.com/whosonfirst/go-whosonfirst-browser) and [go-whosonfirst-spelunker](https://github.com/whosonfirst?q=go-whosonfirst-spelunker&type=all&language=&sort=) packages.

Specifically, the first (`whosonfirst-www-spelunker`) is written in Python and has a sufficiently complex set of requirements that spinning up a new instance was difficult. By rewriting it in Go the hope is to eliminate, or at least minimize, these external requirements and to make it easier to deploy the Spelunker to "serverless" environments like AWS Lambda or Function URLs. The second (`go-whosonfirst-browser`) developed a sufficiently large and complex code base that starting from scratch, and copying and adapting existing functionality, seemed easier than trying to refactor everything.
