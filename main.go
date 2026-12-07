package main

import (
	"fmt"
	"os"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/https"
)

func main() {
	if serving(os.Args[1:]) {
		if err := https.Start(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	laravel.Run(bootstrap.Options())
}

// serving reports whether the command line starts the web server: no command,
// or serve.
func serving(args []string) bool {
	return len(args) == 0 || args[0] == "serve"
}
