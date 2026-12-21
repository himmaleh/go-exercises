package main

import "fmt"

type MusicLibrary struct {
	MusicGenre string
	ArtistName string
	Year       int
}

func makeAPlaylist(playlist MusicLibrary) {

	// fmt.Println("create a playlist with these artists ", playlist.ArtistName)
	playlist.ArtistName = "jukaa, wealstarcks, megan mcduffee, SALEM, fugeance"
	fmt.Println("create a playlist with these artists ", playlist.ArtistName)
}

func duplicatePlaylist(playlist *MusicLibrary) {

	//	fmt.Println("create a playlist with these artists ", playlist.ArtistName)
	playlist.ArtistName = "jukaa, wealstarcks, megan mcduffee, SALEM, fugeance"
	fmt.Println("create a playlist with these artists ", playlist.ArtistName)
}

func main() {

	musicCollection := MusicLibrary{

		MusicGenre: "electronic,dub,classical,trance,breakbeat",
		ArtistName: "tenshu, mala x magugu, neekeetone, om unit, dayzero",
		Year:       2027,
	}

	makeAPlaylist(musicCollection)
	fmt.Println("-------------------------------------------------------------------------------")
	duplicatePlaylist(&musicCollection)
	fmt.Println("duplicateplaylist value", musicCollection.ArtistName)
	fmt.Println("-------------------------------------------------------------------------------")
	fmt.Println("create a playlist out of these artists *inside main*", musicCollection.ArtistName)

}
