// Command fakebfc stands in for bfc in the packing script's tests: it
// prints "bfc <version>" for "bfc version".
package main

import (
	"fmt"
	"os"
)

var version = "dev"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println("bfc " + version)
		return
	}
	os.Exit(2)
}
