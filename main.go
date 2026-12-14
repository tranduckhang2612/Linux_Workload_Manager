package main

import (
	"fmt"
	// "log"
	"os"
	"os/exec"
)
func main(){
	cmd := exec.Command("sleep", "20")

	err := cmd.Start()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Parent PID: ", os.Getpid())
	fmt.Println("Child PID: ", cmd.Process.Pid)

	err = cmd.Wait()
	if err !=nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Process finished")
}