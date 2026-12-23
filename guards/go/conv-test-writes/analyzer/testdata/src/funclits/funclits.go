package funclits

// hook is called from outside the test files, where its calls are not
// followed.
var hook func(path string)

func callHook() { hook("testdata") }
