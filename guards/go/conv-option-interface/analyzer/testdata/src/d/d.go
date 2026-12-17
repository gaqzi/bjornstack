package d

type options struct{}

// Option has apply, but it returns an error.
type Option interface { // want `Option must be an interface`
	apply(*options) error
}
