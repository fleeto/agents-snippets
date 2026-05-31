package main

import (
	"fmt"
	"os"

	"github.com/dusti/agent-rules-pack/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "agent-rules-pack:", err)
		os.Exit(1)
	}
}
