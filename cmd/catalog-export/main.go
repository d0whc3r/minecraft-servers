// Command catalog-export builds the official catalog GitHub Release asset.
package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/d0whc3r/minecraft-servers/internal/catalog"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: catalog-export <release-tag> <output-file>")
		os.Exit(2)
	}
	var data bytes.Buffer
	if err := catalog.Export(&data, os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[2], data.Bytes(), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write catalog bundle: %v\n", err)
		os.Exit(1)
	}
}
