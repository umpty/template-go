// Command template-go prints a greeting.
package main

import (
	"fmt"
	"os"

	"github.com/umpty/template-go/internal/greet"
)

func main() {
	if _, err := fmt.Fprintln(os.Stdout, greet.Greet("world")); err != nil {
		fmt.Fprintln(os.Stderr, "template-go:", err)
		os.Exit(1)
	}
}
