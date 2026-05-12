package main

import (
	"fmt"
	"os"
)

// version is overridden at build time via -ldflags "-X main.version=x.y.z".
var version = "dev"

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Printf("ab-controller %s\n", version)
	return nil
}
