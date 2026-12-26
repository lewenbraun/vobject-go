package main

import (
	"os"

	"github.com/lewenbraun/vobject/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args, os.Stdin, os.Stdout, os.Stderr))
}
