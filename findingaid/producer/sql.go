package producer

import (
	"context"
	gosql "database/sql"
	"fmt"
	"net/url"
	"sync"

	"github.com/whosonfirst/go-whosonfirst/v5/findingaid"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer/sql"
)

// SQLProducer is a Producer that stores ID-to-repo mappings in the "catalog" and "sources" tables of a SQL database.
type SQLProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by SQLProducer.
	Producer
	// engine is the database driver name.
	engine string
	// db is the database that the finding aid is written to.
	db *gosql.DB
	// batch groups writes to db in to transactions.
	batch *sql.Batch
	// path_repo is the optional property path holding the repository name; if empty wof:repo is used.
	path_repo string
	// sources maps repository names to their IDs in the "sources" table of this database.
	sources sync.Map
	// duplicates reports IDs with more than one repository.
	duplicates duplicates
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
		batch:     sql.NewBatch(db, sql.DefaultBatchSize),
		path_repo: path_repo,
	}

	return p, nil
}

// PopulateWithIterator iterates 'iterator_sources' with the iterator for 'iterator_uri', storing each record's ID and
// repository in the database, skipping alternate geometry files. A repository already listed in the database keeps its ID.
func (p *SQLProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {
	return populateConsumers(ctx, iterator_uri, iterator_sources, p)
}

func (p *SQLProducer) pathRepo() string {
	return p.path_repo
}

// consume stores one record in the current transaction.
func (p *SQLProducer) consume(ctx context.Context, rec record) error {

	p.duplicates.add(rec.id, rec.repo)

	exec, err := p.batch.Executor(ctx)

	if err != nil {
		return err
	}

	repo_id, err := p.ensureSource(ctx, exec, rec.repo)

	if err != nil {
		return fmt.Errorf("Failed to retrieve repo for %s, %w", rec.path, err)
	}

	err = sql.AddToCatalog(ctx, exec, rec.id, repo_id)

	if err != nil {
		return fmt.Errorf("Failed to store %s, %w", rec.path, err)
	}

	err = p.batch.Wrote()

	if err != nil {
		// The repositories added by this transaction may not have been stored
		p.sources.Clear()
		return err
	}

	return nil
}

// finish commits the records stored so far, even if some others failed.
func (p *SQLProducer) finish(ctx context.Context, failed bool) error {

	err := p.batch.Commit()

	if err != nil {
		p.sources.Clear()
		return err
	}

	return nil
}

// ensureSource returns the ID of the repository 'repo_name', making sure it is listed in the "sources" table.
// A new ID is only created if the database doesn't already have one for that name.
func (p *SQLProducer) ensureSource(ctx context.Context, exec sql.Executor, repo_name string) (int64, error) {

	if v, ok := p.sources.Load(repo_name); ok {
		return v.(int64), nil
	}

	repo_id, exists, err := sql.GetSourceID(ctx, exec, repo_name)

	if err != nil {
		return 0, err
	}

	if !exists {

		repo, _, err := findingaid.GetRepo(ctx, repo_name)

		if err != nil {
			return 0, err
		}

		repo_id = repo.Id

		err = sql.AddToSources(ctx, exec, repo_name, repo_id)

		if err != nil {
			return 0, err
		}
	}

	p.sources.Store(repo_name, repo_id)
	return repo_id, nil
}

// Close reports the number of IDs found with more than one repository and returns nil; the database connection is not closed.
func (p *SQLProducer) Close(ctx context.Context) error {
	p.duplicates.summarize()
	return nil
}
