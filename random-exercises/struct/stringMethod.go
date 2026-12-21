package main

import "fmt"

type websiteList string

func (website websiteList) Describe() {
	fmt.Println("discover amazing music and directly support the artists on", website)
}

func main() {
	var musicWebsite websiteList = "bandcamp"
	var pitchfork websiteList = "pitchfork"
	musicWebsite.Describe()
	pitchfork.Describe()

}
