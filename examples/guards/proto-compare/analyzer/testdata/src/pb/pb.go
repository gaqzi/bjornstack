// Package pb stands in for generated code: Order has the ProtoReflect
// method every generated message has.
package pb

type Message interface{}

type Order struct{ ID string }

func (*Order) ProtoReflect() Message { return nil }

type Plain struct{ ID string }
