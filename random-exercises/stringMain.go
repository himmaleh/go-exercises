package main

import (
	"fmt"
	"strings"
)

func main() {
	var s1 string
	var s2 string
	s1 = strings.Repeat("Run", 10)
	s2 = strings.Replace(s1, "R", "N", 5)
	fmt.Println(s1, s2)

}