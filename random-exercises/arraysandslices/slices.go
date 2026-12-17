package main

import "fmt"

func main() {

	var primes = [5]int{2, 5, 7, 11, 13}
	var s []int = primes[2:5]
	fmt.Println(s)

	var array1 = [6]int{1, 2, 3, 4, 6, 7}
	firstSlice := array1[2:6]
	fmt.Println(firstSlice)
}
