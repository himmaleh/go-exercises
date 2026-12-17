package main

import (
	"fmt"
	"strings"
)

func main() {

	var s1 string
	var s2 []string
	var s3 string
	var s4 string
	s1 = "I need a glass water bottle."
	s2 = strings.Split(s1, "t")
	s3 = strings.ToLower(s1)
	s4 = strings.ToUpper(s1)

	fmt.Println(s2)
	fmt.Println(s3)
	fmt.Println(s4)
}
