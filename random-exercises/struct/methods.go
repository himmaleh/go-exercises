package main

import "fmt"

type WebsiteCatalogue struct {
	name     string
	pagelist string
}

// method with value receiver
func (website WebsiteCatalogue) pitchfork() {
	fmt.Println("welcome to ", website.name)
	fmt.Println("you can browse through", website.pagelist)

}

func (website WebsiteCatalogue) bandcamp() {
	fmt.Println("welcome to ", website.name)
	fmt.Println("you can browse through", website.pagelist)
}

func main() {

	pitchforkWebsite := WebsiteCatalogue{
		name:     "Pitchfork | The Most Trusted Voice in Music.",
		pagelist: "albums, artists, reviews, best new music",
	}

	bandcampWebsite := WebsiteCatalogue{
		name:     "Bandcamp | Discover amazing music and directly support the artists.",
		pagelist: "holiday guide, reviews, bandcamp daily, fan collections ",
	}

	pitchforkWebsite.pitchfork()
	fmt.Println("-------------------")
	bandcampWebsite.bandcamp()

}
