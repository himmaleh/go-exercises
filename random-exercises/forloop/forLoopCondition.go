package main

import "fmt"

func main() {
	readHours := 1

	for readHours < 9 {
		fmt.Printf("i've been studying for %d hours \n", readHours)
		readHours = readHours + 3
	}
}
