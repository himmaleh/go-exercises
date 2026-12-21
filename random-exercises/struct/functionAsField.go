package main

import "fmt"

type WebsiteCatalog struct {
	name string

	pagelist string
	index    func(homepage WebsiteCatalog)
}

func indexPage(homepage WebsiteCatalog) {

	fmt.Println("Welcome to", homepage.name)
	fmt.Println("list of pages in this website: ", homepage.pagelist)
}

// func articleCatalogue(listofPages WebsiteCatalog) {
// 	fmt.Println("read about any of these: ", listofPages.pagelist)
// }

func main() {
	musicWebsite := WebsiteCatalog{
		name:     "Pitchfork | The Most Trusted Voice in Music.",
		pagelist: "albums, artists, reviews, best new music",
		index:    indexPage,
		// list: articleCatalogue,
	}
	musicWebsite.index(musicWebsite)
	// fmt.Println()
}
