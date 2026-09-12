// Package cli defines the command-line interface commands and flags for Silo.
package cli

import (
	"fmt"
)

// Version info for Silo CLI
const (
	Version = "0.1.0-dev"
	AppName = "silo"
)

// Execute initializes and runs the root Silo command.
func Execute() error {
	fmt.Printf("%s v%s — secure environment isolation\n", AppName, Version)
	return nil
}
