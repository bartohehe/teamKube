module github.com/bartohehe/teamkube

go 1.25.0

// The frontend lives in web/ next to the Go embed package, so npm's
// node_modules sits inside the module tree. Some npm packages ship .go
// files, which would break `go test ./...` and golangci-lint.
ignore ./web/node_modules
