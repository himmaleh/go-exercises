package main

import "fmt"

func main() {

	digitalLibrary := map[string]string{ // map [key type] value type { key value pairs}

		"nadezhda krupskaya":     "memories of lenin",
		"peter kropotkin":        "the conquest of bread",
		"aleksandr solzheintsyn": "the gulag archipelago",
		"eugenia ginzburg":       "journey into the whirlwind",
		"ivan turgenve":          "fathers and sons",
	}
	writer := "vladimir sorokin" // checking if this key is present in the map
	fmt.Println("another book by vladimir sorokin is..", digitalLibrary[writer])
	title, exists := digitalLibrary[writer]
	if exists {
		fmt.Println("title by sorokin:", title)
		// fmt.Println("exists: ", exists)
	} else {
		fmt.Println("currently we have no books by sorokin, consider reading these titles instead")
		// fmt.Println(digitalLibrary)
		for writer, title := range digitalLibrary {
			fmt.Println(writer, title)
		}

	}
}
