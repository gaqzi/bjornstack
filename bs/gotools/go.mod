// The tools by others that bjornstack's flake builds, apart from the bs
// module so that their dependencies are not its own (bs-lblc).
module github.com/gaqzi/bjornstack/bs/gotools

go 1.27

tool github.com/nao1215/gomagi/cmd/gomagi

require (
	github.com/nao1215/gomagi v0.11.1 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
)
