package producer

import (
	"context"
	gosql "database/sql"
	"fmt"
	"io"
	"net/url"

	"github.com/whosonfirst/go-whosonfirst/v5/findingaid"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// SQLProducer is a Producer that stores ID-to-repo mappings in the "catalog" and "sources" tables of a SQL database.
type SQLProducer struct {
	Producer
	engine    string
	db        *gosql.DB
	path_repo string
}

func init() {
	MustRegisterProducer(context.Background(), "sql", NewSQLProducer)
}

// NewSQLProducer returns a new SQLProducer for 'uri' in the form sql://{ENGINE}?dsn={DSN}. The optional ?path-repo
// parameter is a path to the property in each record holding the repository name (instead of wof:repo).
// It returns an error if the database can't be opened or initialized.
func NewSQLProducer(ctx context.Context, uri string) (Producer, error) {

	db, engine, err := sql.CreateDB(ctx, uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create database, %w", err)
	}

	u, _ := url.Parse(uri)

	q := u.Query()

	path_repo := q.Get("path-repo")

	p := &SQLProducer{
		engine:    engine,
		db:        db,
		path_repo: path_repo,
	}

	return p, nil
}

// PopulateWithIterator iterates 'iterator_sources' with the iterator for 'iterator_uri', storing each record's ID and
// repository in the database. Iteration stops (returning nil) at the first alternate geometry file encountered.
func (p *SQLProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {

	iter, err := iterate.NewIterator(ctx, iterator_uri)

	if err != nil {
		return fmt.Errorf("Failed to create iterator, %w", err)
	}

	for rec, err := range iter.Iterate(ctx, iterator_sources...) {

		if err != nil {
			return err
		}

		id, uri_args, err := uri.ParseURI(rec.Path)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to parse %s, %w", rec.Path, err)
		}

		if uri_args.IsAlternate {
			rec.Body.Close()
			return nil
		}

		// Get wof:repo

		body, err := io.ReadAll(rec.Body)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to read %s, %w", rec.Path, err)
		}

		var repo *findingaid.FindingAidRepo
		var exists bool

		if p.path_repo != "" {
			repo, exists, err = findingaid.GetRepoWithBytesForPath(ctx, body, p.path_repo)
		} else {
			repo, exists, err = findingaid.GetRepoWithBytes(ctx, body)
		}

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to retrieve repo for %s, %w", rec.Path, err)
		}

		repo_id := repo.Id
		repo_name := repo.Name

		if !exists {

			err = sql.AddToSources(ctx, p.db, repo_name, repo_id)

			if err != nil {
				rec.Body.Close()
				return fmt.Errorf("Failed to store %s, %w", repo_name, err)
			}
		}

		err = sql.AddToCatalog(ctx, p.db, id, repo_id)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to store %s, %w", rec.Path, err)
		}

		rec.Body.Close()
	}

	return nil
}

// Close does nothing and returns nil; the database connection is not closed.
func (p *SQLProducer) Close(ctx context.Context) error {
	return nil
}
