// Passes a-no-testing-testing: the caller chooses the directory (forbidigo).
// Catalog row a-no-testing-testing (docs/guards/go-catalog.md), source go.md bb-setup.

package good

// Store keeps its files in one directory.
type Store struct{ dir string }

// NewStore keeps files in dir; a test passes t.TempDir().
func NewStore(dir string) *Store { return &Store{dir: dir} }

// Dir is where the store keeps its files.
func (s *Store) Dir() string { return s.dir }
