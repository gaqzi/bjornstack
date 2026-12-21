package stale

type Listed int

const (
	ListedOne Listed = iota + 1 //nolint:enumstart // want `//nolint:enumstart silences nothing`
	ListedTwo
)

type Several int

const (
	SeveralOne Several = iota + 1 //nolint:errcheck,enumstart // want `//nolint:enumstart silences nothing`
	SeveralTwo
)

type Unjudged int

const (
	UnjudgedOne   Unjudged = iota + 1 //nolint
	UnjudgedTwo                       //nolint:all
	UnjudgedThree                     //nolint:errcheck
	UnjudgedFour                      //nolint:chansize
	UnjudgedFive                      //nolint:enumstart,all
)
