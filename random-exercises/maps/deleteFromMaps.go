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
	delete(digitalLibrary, "ivan turgenve") // remove this key with value
	fmt.Println("titles after removing turgeneve from the library:")
	for _, title := range digitalLibrary {
		fmt.Println(title)
	} // order of keys does not matter

}
