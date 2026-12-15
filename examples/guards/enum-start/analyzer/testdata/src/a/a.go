package a

type Operation int

const (
	Add Operation = iota // want `enum Operation starts at zero, so an unset Operation reads as Add`
	Remove
)

type Color uint8

const (
	Red Color = iota + 1
	Green
)

type Weekday int

const (
	_ Weekday = iota
	Monday
	Tuesday
)

type Level int

const (
	// Parentheses around iota do not hide it.
	Debug Level = (iota) // want `enum Level starts at zero`
	Info
)

const (
	untypedA = iota
	untypedB
)

type Ratio float64

const (
	Half Ratio = iota
	Full
)

type State int

const Idle State = iota // want `enum State starts at zero`

const (
	Bits Operation = 1 << iota
	More
)
