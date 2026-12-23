package main

import "fmt"

type websiteType struct {
	websiteName     string
	websiteDescribe string
}

func main() {
	// struct version
	websiteStruct := websiteType{
		websiteName:     "bandcamp and soundcloud",
		websiteDescribe: "online music streaming",
	}

	// map version
	websiteMap := map[string]string{
		"websiteName":     "pitchfork and boomkat",
		"websiteDescribe": "online music reviews",
	}

	fmt.Println("------using struct---------")
	fmt.Println("streaming music from", websiteStruct.websiteName)
	fmt.Println("-------using map-------------")
	fmt.Println("reading album reviews on", websiteMap["websiteName"])
}
