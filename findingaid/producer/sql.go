package producer

import (
	"context"
	gosql "database/sql"
	"fmt"
	"io"
	"net/url"
	"sync"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// SQLProducer is a Producer that stores ID-to-repo mappings in the "catalog" and "sources" tables of a SQL database.
type SQLProducer struct {
	// Producer is the embedded interface; it is left nil and its methods are implemented by SQLProducer.
	Producer
	// engine is the database driver name.
	engine string
	// db is the database that the finding aid is written to.
	db *gosql.DB
	// path_repo is the optional property path holding the repository name; if empty wof:repo is used.
	path_repo string
	// sources maps repository names to their IDs in the "sources" table of this database.
	sources sync.Map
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
// repository in the database, skipping alternate geometry files. A repository already listed in the database keeps its ID.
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
			continue
		}

		// Get wof:repo

		body, err := io.ReadAll(rec.Body)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to read %s, %w", rec.Path, err)
		}

		repo_id, err := p.ensureSource(ctx, body)

		if err != nil {
			rec.Body.Close()
			return fmt.Errorf("Failed to retrieve repo for %s, %w", rec.Path, err)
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

// ensureSource returns the ID of the repository named in 'body', making sure it is listed in the "sources" table.
// A new ID is only created if the database doesn't already have one for that name.
func (p *SQLProducer) ensureSource(ctx context.Context, body []byte) (int64, error) {

	var repo_name string

	if p.path_repo != "" {

		rsp := gjson.GetBytes(body, p.path_repo)

		if !rsp.Exists() {
			return 0, fmt.Errorf("Path (%s) does not exist", p.path_repo)
		}

		repo_name = rsp.String()

	} else {

		name, err := properties.Repo(body)

		if err != nil {
			return 0, fmt.Errorf("Failed to derive repo, %w", err)
		}

		repo_name = name
	}

	if v, ok := p.sources.Load(repo_name); ok {
		return v.(int64), nil
	}

	repo_id, exists, err := sql.GetSourceID(ctx, p.db, repo_name)

	if err != nil {
		return 0, err
	}

	if !exists {

		repo, _, err := findingaid.GetRepo(ctx, repo_name)

		if err != nil {
			return 0, err
		}

		repo_id = repo.Id

		err = sql.AddToSources(ctx, p.db, repo_name, repo_id)

		if err != nil {
			return 0, err
		}
	}

	p.sources.Store(repo_name, repo_id)
	return repo_id, nil
}

// Close does nothing and returns nil; the database connection is not closed.
func (p *SQLProducer) Close(ctx context.Context) error {
	return nil
}
