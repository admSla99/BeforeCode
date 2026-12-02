// Command fakebfc stands in for bfc.exe in the install script tests on
// Windows. The tests append "\nBFCTAG=<tag>\n" to the built file, so each
// fake release holds different bytes; "fakebfc version" prints that tag.
package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	tag := "unknown"
	if exe, err := os.Executable(); err == nil {
		if data, err := os.ReadFile(exe); err == nil {
			if i := bytes.LastIndex(data, []byte("\nBFCTAG=")); i >= 0 {
				tag = string(bytes.TrimSpace(data[i+len("\nBFCTAG="):]))
			}
		}
	}
	fmt.Printf("bfc %s\n", tag)
}
