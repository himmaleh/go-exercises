package main

import "fmt"

func browseCollection(collection map[string]string, writer string, title string) {
	currentCollection, exists := collection[writer]

	if exists {
		fmt.Printf("we have %s by %s, feel free to read it online!\n", currentCollection, writer)
	} else {
		fmt.Printf("so sorry %s is not present in our current collection\n", writer)
	}

func main() {

	digitalLibrary := map[string]string{ // map [key type] value type { key value pairs}

		"nadezhda krupskaya":     "memories of lenin",
		"peter kropotkin":        "the conquest of bread",
		"aleksandr solzheintsyn": "the gulag archipelago",
		"eugenia ginzburg":       "journey into the whirlwind",
		"ivan turgenve":          "fathers and sons",
	}

	browseCollection(digitalLibrary, "vladimir sorokin", "the blizzard") // not available
	browseCollection(digitalLibrary, "nadezhda krupskaya", "memories of lenin")
}
