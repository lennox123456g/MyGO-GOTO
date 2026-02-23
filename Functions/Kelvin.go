package main

import "fmt"

//KelvinToCelsius convers k to c
func kelvinToCelsius(k float64) float64 {
	k -= 273.15
	return k //The result of the calculation is delivered
	//back to the caller with the return keyword, w
}

func main() {
	kelvin := 294.0
	celsius := kelvinToCelsius(kelvin)
	fmt.Println(kelvin, "º k is", celsius, "º c")
}
