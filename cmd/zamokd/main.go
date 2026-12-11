// zamokd — runtime secret broker for Palac Cmoka.
//
// Phase 0: schema definitions and health.read only.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "zamokd: Phase 0 — schemas only")
	os.Exit(1)
}
