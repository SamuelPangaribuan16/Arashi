// command hare provides main CLI.
package main

import (
	"flag"
	"fmt"
	"os"

	"go.bfi.io/bfitech/hare"
)

func main() {
	showVersion := flag.Bool("v", false, "Show version and exit.")
	flag.Parse()

	dummy := hare.NewDummy("hello world")
	if *showVersion {
		fmt.Printf("hare version: %s, revision: %s\n",
			hare.Version, hare.Revision)
		os.Exit(0)
	}

	fmt.Println(dummy.Path)
}
