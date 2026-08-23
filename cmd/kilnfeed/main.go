package main

import (
	"os"

	"github.com/lacsar712/kilnfeed/internal/app"
)

func main() {
	os.Exit(app.RunCLI())
}
