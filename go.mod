module github.com/opus-domini/faber

go 1.27.5

// web/ holds the source of the interface and its node_modules, never Go code.
ignore ./web

require (
	github.com/spf13/cobra v1.10.2
	github.com/spf13/pflag v1.1.0
	github.com/yuin/goldmark/v2 v2.2.0
	golang.org/x/mod v0.44.0
	golang.org/x/net v0.65.0
)

require github.com/inconshreveable/mousetrap v1.1.0 // indirect
