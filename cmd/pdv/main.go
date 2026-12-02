// Command pdv is the short-name entry point for port-detective.
//
// It delegates execution directly to internal/cli.
package main

import (
	"github.com/EquityQ/port-detective/internal/cli"
)

func main() {
	cli.Execute()
}
