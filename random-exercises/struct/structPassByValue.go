/*
  - list of types in go which are passed by value: (copy not reference)
  - basic types: int, float32, float64, bool, string, complex64,
  - arrays
  - structs // passed by value
  - pointers
    *
*/
package main

import "fmt"

type MusicLibrary struct {
	MusicGenre string
	//	ArtistName string
	//	AlbumName  string
	Year int
}

func printlibraryContents(music MusicLibrary) { // copy value
	music.Year = 2028 //attemp to modify year in the function
	fmt.Println("year of release in function:", music.Year)

}

func main() {
	mymusic := MusicLibrary{"electronic", 2027}
	fmt.Println("year of release in main before function call:", mymusic.Year)
	printlibraryContents(mymusic)
	fmt.Println("year of release in main after function call:", mymusic.Year)

}
