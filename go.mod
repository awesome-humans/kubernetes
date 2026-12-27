module github.com/awesome-humans/kubernetes

go 1.27.0

toolchain go1.27.5

require go.yaml.in/yaml/v4 v4.0.0

require (
	github.com/BurntSushi/toml v1.4.1-0.20240526193622-a339e1f7089c // indirect
	golang.org/x/exp/typeparams v0.0.0-20231108232855-2478ac86f678 // indirect
	golang.org/x/mod v0.41.0 // indirect
	golang.org/x/sync v0.23.0 // indirect
	golang.org/x/tools v0.51.0 // indirect
	honnef.co/go/tools v0.8.2 // indirect
)

tool (
	github.com/awesome-humans/kubernetes/cmd/checks
	honnef.co/go/tools/cmd/staticcheck
)

// An npm package ships Go source, which ./... would otherwise build.
ignore ./node_modules
