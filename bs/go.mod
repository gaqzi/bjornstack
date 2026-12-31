module github.com/gaqzi/bjornstack/bs

go 1.27

tool github.com/gaqzi/bjornstack/guards/go/cmd/bs-guards-go

require github.com/stretchr/testify v1.12.1

require (
	github.com/gaqzi/bjornstack/guards/go v0.0.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

// The guards are the checkout's, not a released version.
replace github.com/gaqzi/bjornstack/guards/go => ../guards/go
