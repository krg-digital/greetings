package main

import (
	"flag"
	"fmt"
	"os"

	"nah.works/greetings"
	"nah.works/internal/flags"
)

var (
	names   flags.StringSlice
	verbose = flag.Bool("v", false, "verbose output")
)

func main() {
	flag.Var(&names, "name", "name to greet (repeatable, comma-delimited)")
	flag.Parse()

	if *verbose {
		fmt.Println("Verbose mode: on")
	}

	if len(names) == 0 {
		fmt.Println("No names passed in, so nothing to do. Goodbye, whoever you are!")
		os.Exit(0)
	}

	msgs, err := greetings.Hellos(names)
	if err != nil {
		fmt.Fprintf(os.Stderr, "oops: %v\n", err)
		os.Exit(1)
	}

	for _, msg := range msgs {
		fmt.Println(msg)
	}
}
