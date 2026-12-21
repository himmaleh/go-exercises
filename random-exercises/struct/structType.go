package main

import "fmt"

type MusicLibrary struct {
	MusicGenre string
	ArtistName string
	AlbumName  string
	Year       int
}

func main() {

	var music MusicLibrary

	music.AlbumName = "Shy Occult"
	music.ArtistName = "Burial"
	music.MusicGenre = "electronic, ambient, dubstep"
	music.Year = 2027
	fmt.Printf("%s will be releaing %s in %d\n\n", music.ArtistName, music.AlbumName, music.Year)

	music.AlbumName = "Inferno"
	music.ArtistName = "Boards Of Canada"
	music.MusicGenre = "alternative,electronic"
	music.Year = 2026
	// music.IsReleased = false // can not add new field which is not defined in struct
	fmt.Println(music)

}
