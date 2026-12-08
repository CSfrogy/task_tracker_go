package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

func main() {

	now := time.Now()

	t := newTask(1, "test", "todo", now, now)

	data, err := json.MarshalIndent(t, "", " ")

	if err != nil {
		fmt.Fprint(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println(string(data))

	// for i, arg := range os.Args {
	// 	// fmt.Printf("%d %s\n", i,arg)
	// }
}
