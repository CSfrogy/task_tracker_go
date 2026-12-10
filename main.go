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

	tasks, err := loadTasks()
	if err != nil {
		fmt.Fprintln(os.Stderr,"error:",err)
		os.Exit(1)
	}



	command := os.Args[1]

	switch command {
	case "add":
		tasks,err = handleAdd(tasks,os.Args[2:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n",command )
		os.Exit(1)
	}

	




	// for i, arg := range os.Args {
	// 	// fmt.Printf("%d %s\n", i,arg)
	// }
}
