package producer

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	aa_docstore "github.com/aaronland/gocloud/docstore"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer/docstore"
	gc_docstore "gocloud.dev/docstore"
)

/*

> java -Djava.library.path=./DynamoDBLocal_lib -jar DynamoDBLocal.jar
Initializing DynamoDB Local with the following configuration:
Port:	8000
InMemory:	false
DbPath:	null
SharedDb:	false
shouldDelayTransientStatuses:	false
CorsParams:	*

*/

func init() {

	ctx := context.Background()

	MustRegisterProducer(ctx, "awsdynamodb", NewDocstoreProducer)

	for _, scheme := range gc_docstore.DefaultURLMux().CollectionSchemes() {
		MustRegisterProducer(ctx, scheme, NewDocstoreProducer)
	}
}

// DocstoreProducer is a Producer that stores ID-to-repo mappings in a gocloud.dev/docstore collection.
type DocstoreProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by DocstoreProducer.
	Producer
	// scheme is the scheme of the collection URI.
	scheme string
	// collection is the docstore collection that catalog records are written to.
	collection *gc_docstore.Collection
	// path_repo is the optional property path holding the repository name; if empty wof:repo is used.
	path_repo string
	// duplicates reports IDs with more than one repository.
	duplicates duplicates
}

// NewDocstoreProducer returns a new DocstoreProducer for 'uri', which is a docstore collection URI. The optional ?path-repo
// parameter is a path to the property in each record holding the repository name (instead of wof:repo) and is removed
// before the collection is opened. It returns an error if the collection can't be opened.
func NewDocstoreProducer(ctx context.Context, uri string) (Producer, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	path_repo := q.Get("path-repo")
	q.Del("path-repo")

	u.RawQuery = q.Encode()

	uri = u.String()

	collection, err := aa_docstore.OpenCollection(ctx, uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to open collection, %w", err)
	}

	p := &DocstoreProducer{
		scheme:     u.Scheme,
		collection: collection,
		path_repo:  path_repo,
	}

	return p, nil
}

// PopulateWithIterator iterates 'iterator_sources' with the iterator for 'iterator_uri' and stores a catalog document
// for each non-alternate record. Records with ID 0 are skipped for DynamoDB collections.
func (p *DocstoreProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {
	return populateConsumers(ctx, iterator_uri, iterator_sources, p)
}

func (p *DocstoreProducer) pathRepo() string {
	return p.path_repo
}

// consume stores one record.
func (p *DocstoreProducer) consume(ctx context.Context, rec record) error {

	logger := slog.Default().With("path", rec.path, "id", rec.id, "repo", rec.repo)

	// Sigh...

	if rec.id == 0 && strings.Contains(p.scheme, "dynamodb") {
		logger.Warn("Skipping ID 0 because it makes DynamoDB sad")
		return nil
	}

	p.duplicates.add(rec.id, rec.repo)

	err := docstore.AddToCatalog(ctx, p.collection, rec.id, rec.repo)

	if err != nil {
		return fmt.Errorf("Failed to store %s, %w", rec.path, err)
	}

	logger.Debug("Stored record")
	return nil
}

func (p *DocstoreProducer) finish(ctx context.Context, failed bool) error {
	return nil
}

// Close reports the number of IDs found with more than one repository and closes the underlying docstore collection.
func (p *DocstoreProducer) Close(ctx context.Context) error {
	p.duplicates.summarize()
	return p.collection.Close()
}
