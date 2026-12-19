package main

import "fmt"

func main() {

	minerals := []string{"quartz", "feldspar", "mica", "calcite", "olivine", "pyrite", "magnetite", "gypsum", "fluorite", "hematite", "talc", "haltite"}

	for _, m := range minerals {

		if m == "talc" {
			fmt.Println("----this is talc!--")
			continue
		}
		fmt.Println("extracting :", m)

	}
}
