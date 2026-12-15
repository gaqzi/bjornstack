# Breaks c-tool-coverage (docs/guards/go-catalog.md, v-cover-script):
# a second coverage run, split over two lines, outside script/cover.
# Source: go.md tool-coverage.
cover:
	go test -coverpkg=./... \
		-covermode=atomic -coverprofile=cover.out ./...
