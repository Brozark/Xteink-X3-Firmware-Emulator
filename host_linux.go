package main

import (
	"fmt"
	"os/exec"
)

func hide(c *exec.Cmd)  {}
func launch(url string) { fmt.Println(url) }
func guard()            {}
