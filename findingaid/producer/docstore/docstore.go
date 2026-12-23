package docstore

import (
	"context"
	"fmt"

	gc_docstore "gocloud.dev/docstore"
)

// CatalogRecord is the document stored in a docstore collection mapping a Who's On First ID to the name of its repository.
type CatalogRecord struct {
	// Id is the Who's On First ID of the record.
	Id int64 `docstore:"id"`
	// RepoName is the name of the repository containing the record.
	RepoName string `docstore:"repo_name"`
}

// AddToCatalog stores a CatalogRecord mapping 'id' to 'repo_name' in 'collection', unless a document for 'id'
// with the same repo name is already present.
func AddToCatalog(ctx context.Context, collection *gc_docstore.Collection, id int64, repo_name string) error {

	test_doc := map[string]any{
		"id":        id,
		"repo_name": "",
	}

	err := collection.Get(ctx, test_doc)

	if err == nil {

		if test_doc["repo_name"] == repo_name {
			return nil
		}
	}

	doc := &CatalogRecord{
		Id:       id,
		RepoName: repo_name,
	}

	err = collection.Put(ctx, doc)

	if err != nil {
		return fmt.Errorf("Failed to put catalog record for %d, %w", id, err)
	}

	return nil
}
