package main

import "fmt"

type MusicLibrary interface {
	StreamInfo() string
}

type soundcloud struct {
	siteName     string
	playerType   string
	streamFormat string
}

type bandcamp struct {
	siteName     string
	playerType   string
	streamFormat string
}

func (s soundcloud) StreamInfo() string {

	return fmt.Sprintf(" %s streams the audio as %s in %s format", s.siteName, s.playerType, s.streamFormat)

}

func (b bandcamp) StreamInfo() string {

	return fmt.Sprintf(" %s streams the audio as %s in %s format", b.siteName, b.playerType, b.streamFormat)

}

func main() {

	streamingSite1 := soundcloud{
		siteName:     "soundcloud",
		playerType:   "chunked hls",
		streamFormat: "160 kbps aac",
	}

	streamingSite2 := bandcamp{
		siteName:     "bandcamp",
		playerType:   "progressive http download",
		streamFormat: "128 kbps mp3",
	}

	fmt.Println(streamingSite1.StreamInfo())
	fmt.Println(streamingSite2.StreamInfo())

}
