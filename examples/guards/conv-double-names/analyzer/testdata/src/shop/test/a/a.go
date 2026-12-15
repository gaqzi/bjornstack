package a

type FakeLedger struct{}

func Order() *OrderBuilder { return &OrderBuilder{} }

type OrderBuilder struct{}
