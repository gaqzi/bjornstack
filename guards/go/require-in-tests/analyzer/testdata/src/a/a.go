package a

import "fmt"

// Store saves names.
type Store interface {
	Save(name string) error
}

// Register saves a name through store.
func Register(store Store, name string) error {
	return store.Save(name)
}

// Pool releases what it holds when Cleanup's function runs. It is not
// a testing type.
type Pool struct{}

// Cleanup runs f.
func (*Pool) Cleanup(f func()) { f() }

// Signup saves name through save.
func Signup(save func(string) error, name string) error {
	return save(name)
}

// Register2 saves a fixed name through save.
func Register2(save func(string) error) error {
	return save("ada")
}

// Deps holds what New needs.
type Deps struct {
	Store Store
}

// Service uses its store.
type Service struct{ deps Deps }

// New builds a Service.
func New(deps Deps) *Service {
	return &Service{deps: deps}
}

// RegisterAny saves a name through v when it is a Store.
func RegisterAny(v any) error {
	return v.(Store).Save("ada")
}

// Print prints v.
func Print(v any) {
	fmt.Println(v)
}

// RunFunc runs f.
func RunFunc(f func()) { f() }

// Gen saves a name through s.
func Gen[T Store](s T) error {
	return s.Save("ada")
}
