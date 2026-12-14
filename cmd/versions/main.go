// Command versions compares every third-party version this repository pins
// with the source that publishes it. It runs from the root of the
// repository, through make versions-check, and no release carries it.
package main

import (
	"cmp"
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/opus-domini/faber/internal/versions"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	token := cmp.Or(os.Getenv("GH_TOKEN"), os.Getenv("GITHUB_TOKEN"))
	code := versions.Run(ctx, os.Stdout, os.DirFS("."), versions.Inventory(), versions.Public(token), time.Now())
	cancel()
	stop()
	os.Exit(code)
}
