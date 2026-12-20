package main

import "fmt"

func main() {

	digitalLibrary := map[string]string{
		"nadezhda krupskaya":     "memories of lenin",
		"peter kropotkin":        "the conquest of bread",
		"aleksandr solzheintsyn": "the gulag archipelago",
		"eugenia ginzburg":       "journey into the whirlwind",
		"ivan turgenve":          "fathers and sons",
	}

	for writer, titles := range digitalLibrary {

		fmt.Println(writer, titles)
	}
}
