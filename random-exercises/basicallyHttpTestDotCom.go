package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	response, err := http.Get("http://www.espn.com")
	if err != nil {
		fmt.Println("I am lazy, there was some error I guess...from URL.")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("I am lazy, there was some error I guess...reading incoming stream.")
	}
	fmt.Println(string(body))
}
