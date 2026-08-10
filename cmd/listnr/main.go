package main

import (
	"fmt"
	"os"

	"github.com/dyl0115/listnr/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "listnr:", err)
		os.Exit(1)
	}
}
