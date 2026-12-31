package main

import (
	"fmt"
)

func main() {
	tasks := []string{
		"write outline",
		"review code",
		"publish code",
	}
	fmt.Println("Slice capacity", cap(tasks))
	fmt.Println(tasks)
	tasks = append(tasks, "publish module")
	fmt.Println("New capacity", cap(tasks))
	fmt.Println(tasks)
}