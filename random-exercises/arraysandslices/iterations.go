package main

import (
	"fmt"
)

func main() {

	brushTypes := []string{"round", "flat", "liner", "script"}

	fmt.Println("types of brushes:")
	for index, brushItem := range brushTypes {
		fmt.Println(index+1, brushItem)
	}

}
