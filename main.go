package main

import (
	"fmt"
	"os"
)

func main() {
	tasks, err := loadTasks()

	if err != nil {
		fmt.Fprint(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("loaded tasks:", len(tasks))

	// for i, arg := range os.Args {
	// 	// fmt.Printf("%d %s\n", i,arg)
	// }
}
