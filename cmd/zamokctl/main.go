// zamokctl — owner tooling for Palac Cmoka runtime secrets.
//
// Phase 0: schema definitions only.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "zamokctl: Phase 0 — schemas only")
	os.Exit(1)
}
