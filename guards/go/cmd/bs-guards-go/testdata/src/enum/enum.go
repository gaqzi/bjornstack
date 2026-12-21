package enum

type Listed int

const (
	ListedUnset Listed = iota //nolint:enumstart // zero is the unset state
	ListedOne
)

type Several int

const (
	SeveralUnset Several = iota //nolint:errcheck,enumstart // several names
	SeveralOne
)

type Bare int

const (
	BareUnset Bare = iota //nolint
	BareOne
)

type Other int

const (
	OtherUnset Other = iota //nolint:errcheck // want `enum Other starts at zero`
	OtherOne
)

type Elsewhere int

// nolint:enumstart on the line above does not count.
const (
	ElsewhereUnset Elsewhere = iota // want `enum Elsewhere starts at zero`
	ElsewhereOne
)

type Plain int

const (
	PlainUnset Plain = iota // want `enum Plain starts at zero`
	PlainOne
)
