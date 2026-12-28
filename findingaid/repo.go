package findingaid

import (
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"sync"

	sfom_id "github.com/sfomuseum/id"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/id"
)

// FindingAidRepo is an internal representation of a WOF-style repository guaranteed to have a unique ID.
type FindingAidRepo struct {
	// Id is the unique ID assigned to the repository.
	Id int64
	// Name is the name of the repository.
	Name string
}

// repo_sources maps repository names to their *FindingAidRepo instances.
var repo_sources *sync.Map

// repo_mu guards the lookup and creation of entries in repo_sources.
var repo_mu *sync.RWMutex

func init() {
	repo_sources = new(sync.Map)
	repo_mu = new(sync.RWMutex)
}

// repo_id_provider creates, on first use, the shared "snowflake://" provider for repository IDs. Its node number
// is chosen at random so that separate processes writing to the same finding aid are unlikely to collide.
var repo_id_provider = sync.OnceValues(func() (sfom_id.Provider[int64], error) {
	uri := fmt.Sprintf("snowflake://?node=%d", rand.IntN(1024))
	return sfom_id.NewInt64Provider(context.Background(), uri)
})

// newRepoID returns a new repository ID, from the provider in 'ctx' (see id.ContextWithProvider) if there is one
// and otherwise from repo_id_provider. These IDs are only used within finding aids, so are not WOF IDs.
func newRepoID(ctx context.Context) (int64, error) {

	if ctx.Value(id.ID_PROVIDER) != nil {
		return id.NewId(ctx)
	}

	pr, err := repo_id_provider()

	if err != nil {
		return 0, fmt.Errorf("Failed to create ID provider, %w", err)
	}

	return pr.NewId(ctx)
}

// GetRepoWithReader reads all of 'r' and returns the result of GetRepoWithBytes.
func GetRepoWithReader(ctx context.Context, r io.ReadSeeker) (*FindingAidRepo, bool, error) {

	body, err := io.ReadAll(r)

	if err != nil {
		return nil, false, fmt.Errorf("Failed to read document, %w", err)
	}

	return GetRepoWithBytes(ctx, body)
}

// GetRepoWithBytes derives the repository name from the wof:repo property of 'body' and returns the result of GetRepo.
func GetRepoWithBytes(ctx context.Context, body []byte) (*FindingAidRepo, bool, error) {

	repo_name, err := properties.Repo(body)

	if err != nil {
		return nil, false, fmt.Errorf("Failed to derive repo, %w", err)
	}

	return GetRepo(ctx, repo_name)
}

// GetRepoWithBytesForPath reads the repository name from the gjson 'path' in 'body' and returns the result of GetRepo.
// It returns an error if 'path' does not exist.
func GetRepoWithBytesForPath(ctx context.Context, body []byte, path string) (*FindingAidRepo, bool, error) {

	rsp := gjson.GetBytes(body, path)

	if !rsp.Exists() {
		return nil, false, fmt.Errorf("Path (%s) does not exist", path)
	}

	repo_name := rsp.String()

	return GetRepo(ctx, repo_name)
}

// GetRepo returns the process-wide FindingAidRepo for 'repo_name', creating it with a new unique ID the first time the name is seen.
// The boolean value is true if the repo already existed.
func GetRepo(ctx context.Context, repo_name string) (*FindingAidRepo, bool, error) {

	repo_mu.Lock()
	defer repo_mu.Unlock()

	var repo *FindingAidRepo

	v, exists := repo_sources.Load(repo_name)

	if !exists {

		// Do we really need a 64-bit integer for this? No, no we don't.
		// But we do need something that will be reliably unique across
		// disparate runs.

		new_id, err := newRepoID(ctx)

		if err != nil {
			return nil, false, fmt.Errorf("Failed to create ID for repo, %w", err)
		}

		repo = &FindingAidRepo{
			Id:   new_id,
			Name: repo_name,
		}

		repo_sources.Store(repo_name, repo)
	} else {
		repo = v.(*FindingAidRepo)
	}

	return repo, exists, nil
}
