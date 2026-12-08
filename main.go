package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	tasks, err := loadTasks()

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("loaded tasks:", len(tasks))

	now := time.Now()
	t := newTask(len(tasks)+1,"test test", "todo",now,now)
	tasks = append(tasks,*t )
	err = saveTasks(tasks)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("saved tasks:", len(tasks))
	// for i, arg := range os.Args {
	// 	// fmt.Printf("%d %s\n", i,arg)
	// }
}
