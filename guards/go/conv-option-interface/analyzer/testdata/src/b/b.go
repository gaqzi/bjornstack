package b

type Option func(*settings) // want `Option must be an interface with an unexported apply\(\*options\) method \(func-options\)`

type settings struct{}
