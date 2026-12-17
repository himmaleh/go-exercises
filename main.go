package main

import (
	"fmt"
	"github.com/fatih/color"
)

func main() {
	
	c := color.New(color.BgHiMagenta).Add(color.FgHiYellow)
	color.Yellow("This text is printed in Yellow.")
	fmt.Println("I want to have lunch now.")
	c.Println("I am so hungry.")
}
