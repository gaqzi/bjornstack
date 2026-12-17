package a

type ValueError struct{ ID string }

func (e ValueError) Error() string { return e.ID } // want `Error\(\) on value receiver ValueError: declare it on \*ValueError`

type unexportedError struct{}

func (unexportedError) Error() string { return "x" }

type Errno int

func (e Errno) Error() string { return "errno" } // want `Error\(\) on value receiver Errno`

type Generic[T any] struct{ v T }

func (g Generic[T]) Error() string { return "generic" } // want `Error\(\) on value receiver Generic\[T\]`

type PointerError struct{ ID string }

func (e *PointerError) Error() string { return e.ID }

type GenericPointer[T any] struct{ v T }

func (g *GenericPointer[T]) Error() string { return "generic" }

// Not the error method: other signatures and names pass.
type Message struct{}

func (Message) Error(code int) string { return "" }

func (Message) String() string { return "" }

func Error() string { return "a function, not a method" }
