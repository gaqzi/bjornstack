package a

import "errors"

type NotFoundError struct{ Name string }

func (e *NotFoundError) Error() string { return e.Name + " not found" }

type ValueError struct{ Code int }

func (e ValueError) Error() string { return "value error" }

type MatchingError struct{ Code int }

func (e *MatchingError) Error() string { return "matching" }

func (e *MatchingError) Is(target error) bool {
	t, ok := target.(*MatchingError)
	return ok && t.Code == e.Code
}

type Config struct{}

func Find(name string) error {
	return &NotFoundError{Name: name}
}

func FindTyped(name string) *NotFoundError { // want `FindTyped returns \*NotFoundError: return it as error`
	return nil
}

func Lookup(name string) (string, *NotFoundError) { // want `Lookup returns \*NotFoundError: return it as error`
	return "", nil
}

func Load() *Config {
	return &Config{}
}

func findUnexported(name string) *NotFoundError {
	return nil
}

func IsNotFound(err error) bool {
	return errors.Is(err, &NotFoundError{}) // want `Is with a fresh \*NotFoundError never matches`
}

func IsNotFoundNew(err error) bool {
	return errors.Is(err, new(NotFoundError)) // want `Is with a fresh \*NotFoundError never matches`
}

func IsValue(err error) bool {
	return errors.Is(err, &ValueError{}) // want `Is with a fresh \*ValueError never matches`
}

func IsValueByValue(err error) bool {
	return errors.Is(err, ValueError{Code: 1})
}

func IsMatching(err error) bool {
	return errors.Is(err, &MatchingError{Code: 1})
}

var errSentinel = &NotFoundError{Name: "x"}

func IsSentinel(err error) bool {
	return errors.Is(err, errSentinel)
}

func AsNotFound(err error) bool {
	var target *NotFoundError
	return errors.As(err, &target)
}
