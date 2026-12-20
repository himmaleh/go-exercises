package main

import "fmt"

func main() {

	digitalLibrary := map[string]string{ // map [key type] value type { key value pairs}

		"nadezhda krupskaya":     "memories of lenin",
		"peter kropotkin":        "the conquest of bread",
		"aleksandr solzheintsyn": "the gulag archipelago",
		"eugenia ginzburg":       "journey into the whirlwind",
		"ivan turgenve":          "fathers and sons",
		"anna akhmatova":         "requiem",
		"vladimir sorokin":       "telluria",
		"tatyana tolstaya":       "pushkin's children",
		"vladimiir sorokin":      "day of the oprichnik",
		"alexandra kollontai":    "the workers opposition",
	}

	fmt.Printf("kropotkin wrote %s \n\n", digitalLibrary["peter kropotkin"])

	// print map using range
	for name, title := range digitalLibrary {
		fmt.Printf("%s was written by %s \n", title, name)
	}

	// check length of the map[]type
	fmt.Println("\ntotal number of books in this digital library are:", len(digitalLibrary))

	digitalLibrary["nadezhda krupskaya"] = "the women worker" // updating the value of key "nadezhda krupskaya"
	fmt.Println("\n\nnadezhda krupskaya also wrote", digitalLibrary["nadezhda krupskaya"])
}
