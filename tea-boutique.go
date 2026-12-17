package main

import (
	"fmt"

	"github.com/fatih/color"
)

func main() {
	var info = "Masala Chai price is 80 rupees."
	color.Blue("Tea Menu: ")
	fmt.Println(info)
	info = "Lemon Tea price is 100 rupees."
	fmt.Println(info)
	info = "Green Tea price is 120 rupees."
	fmt.Println(info)

}
