package main

import (
	"os"

	"github.com/kousha/gometa/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
