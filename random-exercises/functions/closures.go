package main

import (
	"fmt"
)

func createTemperatureAdjuster() (func(change float64) float64, float64) {
	baseTemperature := 90.0

	adjustTempreature := func(change float64) float64 {
		baseTemperature = baseTemperature + change
		return baseTemperature
	}

	return adjustTempreature, baseTemperature

}

func main() {

	adjustTemp, originalTemp := createTemperatureAdjuster()
	adjustTemp(-2.5)
	fmt.Printf("Original temerature is %.1fC\nTemperature after adjustment of -2.5C is %.1fC.\n", originalTemp, adjustTemp(-2.5))
	fmt.Printf("Temperature after adjustment of +2.5C is %.1fC.\n", adjustTemp(+2.5))
	fmt.Printf("Original temperature is %.1f\n", originalTemp)
}
