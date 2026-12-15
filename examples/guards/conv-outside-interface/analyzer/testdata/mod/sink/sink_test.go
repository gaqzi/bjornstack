package sink

type unusedInTests interface {
	Never()
}

func useDeleteInTest(s saver) { _ = s.Delete("x") }
