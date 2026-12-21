package main

type WebsiteCatalog struct {
	name     string
	pagelist string
}

func main() {

	musicWebsite := WebsiteCatalog{
		name:     "Pitchfork | The Most Trusted Voice in Music.",
		pagelist: "albums, artists, reviews, best new music",
	}
}
