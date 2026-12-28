package properties

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/facebookgo/atomicfile"
	"github.com/tidwall/pretty"
	"github.com/whosonfirst/go-whosonfirst/v5/id"
)

// re_name matches property names containing "_x_", as the names of `name:*` properties do.
var re_name *regexp.Regexp

func init() {
	re_name = regexp.MustCompile(`.*_x_.*`)
}

// PropertyType is the (JSON schema) type of a property, which may be a string or any other JSON-decoded value.
type PropertyType any

// Property is a struct that maps to a machine-readable data file describing a Who's On First property.
type Property struct {
	// Id is the unique ID of this property.
	Id int64 `json:"id"`
	// Name is the name of the property, without its prefix.
	Name string `json:"name"`
	// Prefix is the namespace of this property.
	Prefix string `json:"prefix"`
	// Description is a description of the property targeted at humans (rather than machines).
	Description string `json:"description"`
	// Type is the expected (JSON schema) type of this property.
	Type PropertyType `json:"type"`
}

// String returns the fully-qualified name (prefix + ":" + name) of this property
func (p *Property) String() string {
	return fmt.Sprintf("%s:%s", p.Prefix, p.Name)
}

// Filename returns the filename for the serialized representation of this property.
func (p *Property) Filename() string {
	return fmt.Sprintf("%s.json", p.Name)
}

// RelPath returns the relative path (inclusive of filename) for the serialized representation of this property.
func (p *Property) RelPath() string {
	return filepath.Join(p.Prefix, p.Filename())
}

// IsName returns a boolean value indicating whether or not the property name looks like that of a `name:*` property (contains "_x_"). The prefix is not checked.
func (p *Property) IsName() bool {
	return re_name.MatchString(p.Name)
}

// EnsureId assigns a new unique (64-bit) identifier to the property if its ID is -1, otherwise it does nothing.
func (p *Property) EnsureId() error {

	if p.Id != -1 {
		return nil
	}

	ctx := context.Background()
	i, err := id.NewId(ctx)

	if err != nil {
		return fmt.Errorf("Failed to create new ID, %w", err)
	}

	p.Id = i
	return nil
}

// PLEASE GIVE ME A BETTER NAME...
// (20180222/thisisaaronland)

// Write serializes this property as pretty-printed JSON to its RelPath beneath 'dest', which is expected to be a directory.
// Missing parent directories are created and the file is written atomically.
func (p *Property) Write(dest string) error {

	abs_path := filepath.Join(dest, p.RelPath())
	root := filepath.Dir(abs_path)

	_, err := os.Stat(root)

	if os.IsNotExist(err) {

		err = os.MkdirAll(root, 0755)

		if err != nil {
			return fmt.Errorf("Failed to create root directory (%s), %w", root, err)
		}
	}

	enc, err := json.Marshal(p, json.Deterministic(true))

	if err != nil {
		return fmt.Errorf("Failed to serialize property, %w", err)
	}

	fh, err := atomicfile.New(abs_path, 0644)

	if err != nil {
		return fmt.Errorf("Failed to create temporary file for writing, %w", err)
	}

	_, err = fh.Write(pretty.Pretty(enc))

	if err != nil {
		fh.Abort()
		return fmt.Errorf("Failed to write property, %w", err)
	}

	return fh.Close()
}

// NewPropertyFromKey parses 'k' (a "prefix:name" string) and returns a new `Property` instance with an ID of -1.
// It returns an error if 'k' does not contain exactly one colon.
func NewPropertyFromKey(k string) (*Property, error) {

	// PLEASE ACCOUNT FOR THINGS LIKE "src:lbl:centroid"
	// THAT OR PURGE THOSE KEYS FROM THE DATA...
	// (20180222/thisisaaronland)

	parts := strings.Split(k, ":")

	if len(parts) != 2 {
		return nil, fmt.Errorf("Invalid key")
	}

	p := Property{
		Id:          -1,
		Name:        parts[1],
		Prefix:      parts[0],
		Description: "",
		Type:        "",
	}

	return &p, nil
}

// NewPropertyFromFile reads and parses the contents of 'path' and returns a new `Property` instance.
func NewPropertyFromFile(path string) (*Property, error) {

	abs_path, err := filepath.Abs(path)

	if err != nil {
		return nil, fmt.Errorf("Failed to determine absolute path for file, %w", err)
	}

	fh, err := os.Open(abs_path)

	if err != nil {
		return nil, fmt.Errorf("Failed to open '%s' for reading, %w", abs_path, err)
	}

	defer fh.Close()

	return NewPropertyFromReader(fh)
}

// NewPropertyFromReader reads and parses the contents of 'fh' and returns a new `Property` instance.
func NewPropertyFromReader(fh io.Reader) (*Property, error) {

	body, err := io.ReadAll(fh)

	if err != nil {
		return nil, fmt.Errorf("Failed to read contents of reader, %w", err)
	}

	var prop Property

	err = json.Unmarshal(body, &prop)

	if err != nil {
		return nil, fmt.Errorf("Failed to decode property, %w", err)
	}

	return &prop, nil
}
