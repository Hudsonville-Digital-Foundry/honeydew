package main

import (
	_ "time/tzdata" // The container has no time zone files of its own...

	laravel "go.laravel.com"

	"honeydew/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
