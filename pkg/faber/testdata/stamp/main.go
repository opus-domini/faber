// Command stamp prints the build metadata of the binary it is linked into.
package main

import (
	"fmt"

	"github.com/opus-domini/faber/pkg/faber"
)

func main() {
	fmt.Printf("%s|%s\n", faber.Version(), faber.Commit())
}
