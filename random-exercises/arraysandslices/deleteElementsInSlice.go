package main

import (
	"fmt"
	"slices"
)

func deletebyIndex(index int, slice []string) []string {
	return slices.Delete(slice, index, index+1)
	// return append(slice[:index], slice[index+1:]...)
}

func main() {
	brushTypes := []string{"Round", "Wash", "Quill", "Liner", "Hake"}

	fmt.Println("types of brushes: ", brushTypes)
	fmt.Println("length is", len(brushTypes), "capacity is", cap(brushTypes))
	fmt.Println("--------------------------------")

	indexToDelete := 2
	brushTypes = append(brushTypes[:indexToDelete], brushTypes[indexToDelete+1:]...)
	fmt.Println("updated list of brushes without quill", brushTypes)
	fmt.Println("--------------------------------")

	indexToDelete = 1
	updatedBrushes := append(brushTypes[:indexToDelete], brushTypes[indexToDelete+1:]...)
	fmt.Println("list of brushes after deleting wash brush", updatedBrushes)
	fmt.Println("--------------------------------")

	indexToDelete = 1

	updatedBrushes = deletebyIndex(indexToDelete, updatedBrushes)
	fmt.Println("list of brushes after deleting round brush", updatedBrushes)
	fmt.Println("--------------------------------")

}
