package main

import (
	"fmt"
	"math/rand"
)

type kelvin float64

func fakeSensor() kelvin {
	return kelvin(rand.Intn(151) + 150)
}

func realSensor() kelvin {
	return 0 //To do impolement a real sensor
}

func main() {
	sensor := fakeSensor  //Assigns a function to a variable
	fmt.Println(sensor()) //function and method calls are followed by paranthesis

	sensor = realSensor
	fmt.Println(sensor())

}
