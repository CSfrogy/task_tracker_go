package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 2{
		fmt.Fprintln(os.Stderr, "usage: task-cli <command> [arguments]")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add":
		 handleAdd(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "something %q happened\n",command )
	}




	// for i, arg := range os.Args {
	// 	// fmt.Printf("%d %s\n", i,arg)
	// }
}
