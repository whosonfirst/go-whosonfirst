# opensearch

The `opensearch` package implements the [`Spelunker`](../spelunker.go) interface for Who's On First data indexed in an [OpenSearch](https://opensearch.org/) database.

To run the web application with OpenSearch, including how to run a local OpenSearch instance, see the [Spelunker documentation](../../docs/SPELUNKER.md#opensearch).

## Usage

Instances are created with a URI in the form of:

```
opensearch://?client-uri={CLIENT_URI}&reader-uri={READER_URI}&cache-uri={CACHE_URI}
```

Only `client-uri` is required, and each value must be URL-escaped. These parameters are described in the [Spelunker documentation](../../docs/SPELUNKER.md#opensearch).

```
import (
	"context"
	"net/url"

	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spelunker/opensearch"
)

client_uri := "opensearch://localhost:9200/spelunker?require-tls=true"

sp, err := spelunker.NewSpelunker(context.Background(), "opensearch://?client-uri="+url.QueryEscape(client_uri))
```

The `client-uri` value is passed to the [`database/opensearch/client`](../../database/opensearch/client/) package, which uses [opensearch-go](https://github.com/opensearch-project/opensearch-go) to talk to the server. See [client URIs](../../docs/DATABASES.md#client-uris) for its form and parameters.

## Indexing

Index records with [`wof index opensearch`](../../wof/index/):

```
$> ./bin/wof index opensearch \
	-create-index \
	-client-uri 'opensearch://localhost:9200/spelunker?username=admin&password={PASSWORD}&require-tls=true&insecure=true' \
	/usr/local/data/whosonfirst-data-admin-ca
```

The index mappings and settings are in [`database/opensearch/schema/v2`](../../database/opensearch/schema/v2/).

## Things the `opensearch` Spelunker implementation does NOT do yet

* The tag methods, `GetTags`, `HasTag` and `HasTagFaceted`, return `spelunker.ErrNotImplemented`.
* The `tag` filter is ignored (a warning is logged) so results are not restricted by it.
