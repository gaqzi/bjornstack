package other

type Writer interface{ Put(p string) }

func Run(w Writer) { w.Put("testdata") }

func RunAll(ws ...Writer) {
	for _, w := range ws {
		w.Put("testdata")
	}
}
