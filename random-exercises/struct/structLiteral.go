package main

import "fmt"

type MusicLibrary struct {
	MusicGenre string
	// ArtistName string
	//AlbumName  string
	Year int
}

func main() {

	music := MusicLibrary{
		MusicGenre: "electronic, ambient, dubstep",
		Year:       2027,
	}
	fmt.Println(music)
	fmt.Println("music genres to follow in 2027 ", music.MusicGenre)
	fmt.Println("year of release:", music.Year)

	// inline struct literal
	friendsCollection := MusicLibrary{"electronic, glitchpop, breaks", 2027}
	fmt.Printf("my friend is following %s in %d", friendsCollection.MusicGenre, friendsCollection.Year)
}
