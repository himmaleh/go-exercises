package main

import (
	"fmt"
	"io"
	"os"
)

func main() {

	greeting := greet("chs")
	s := fmt.Sprint(greeting)
	io.WriteString(os.Stdout, s) // Ignoring error for simplicity

}

// language represents the language's code

type language string

// phrasebook holds greetings for each supported language

var phrasebook = map[language]string{

	"el":  "Χαίρετε Κόσμε",    // Greek
	"en":  "Hello world",      // English
	"fr":  "Bonjour le monde", // French
	"he":  "שלום עולם",        // Hebrew
	"ur":  "ہیلو دنیا",        // Urdu
	"chs": "你好 世界",            // Chinese
}

//greet says hello to the world in various languages

func greet(l language) string {

	greeting, ok := phrasebook[l]
	if !ok {
		return fmt.Sprintf("unsupported language: %q", l)
	}

	return greeting
}
