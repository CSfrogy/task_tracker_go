package main

import (
	"errors"
	"strings"
)

func handleAdd(tasks []task, args []string)([]task,error){
	//build desc, then we remove any space and tabs, to be sure that final string will be clean
	description := strings.TrimSpace(strings.Join(args," "))
	
	// if the description is empty and we proceed to submit,then error wil appear
	if description == ""{
		return tasks, errors.New(`add needs a description, for example: task-cli add "Buy produces"`)
	}
	return tasks,nil
}