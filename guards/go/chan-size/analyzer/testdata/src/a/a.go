package a

const workers = 8

type Event struct{}

type Bus struct {
	events chan Event
}

func Unbuffered() chan int {
	return make(chan int)
}

func SizeZeroAndOne() (chan int, chan int) {
	return make(chan int, 0), make(chan int, 1)
}

func ConstantOne() chan int {
	const one = 1
	return make(chan int, one)
}

func Large() chan int {
	return make(chan int, 64) // want `channel buffer is not 0 or 1`
}

func NamedConstant() chan int {
	return make(chan int, workers) // want `channel buffer is not 0 or 1`
}

func Variable(n int) chan int {
	return make(chan int, n) // want `channel buffer is not 0 or 1`
}

func CommentAbove() chan int {
	// One slot per worker: each worker sends one result and exits, so the
	// channel never holds more than workers values and no send blocks.
	return make(chan int, workers)
}

func TrailingComment() chan int {
	return make(chan int, workers) // one result per worker; sends never block
}

func CommentTwoLinesAbove() chan int {
	// This comment is about something else.

	return make(chan int, workers) // want `channel buffer is not 0 or 1`
}

type ChanAlias chan Event

func NamedChanType() ChanAlias {
	return make(ChanAlias, 16) // want `channel buffer is not 0 or 1`
}

func InStructLiteral() *Bus {
	return &Bus{
		events: make(chan Event, 32), // want `channel buffer is not 0 or 1`
	}
}

func SliceMakeIsIgnored() []int {
	return make([]int, 64)
}
