package main

import (
	"fmt"
	"math"
)

type location struct {
	lat, long float64
}

type world struct {
	radius float64
}

//Mars has a volumetric mean radius of 3,389.5 kilometers. Rather than declare 3389.5 as a
//constant, use the world type to declare Mars as one of many possible worlds:

var mars = world{radius: 3389.5} //maars is part of the world

//Then a distance method is attached to the world type, giving it access to the radius field. It
//accepts two parameters, both of type location, and will return a distance in kilometers:

//The location type uses degrees for latitude and longitude, but the math functions in the
//standard library use radians. Given that a circle has 360 or 2π radians, the following
//function performs the necessary conversion:

// rad converts degrees to radians.
func rad(deg float64) float64 {
	return deg * math.Pi / 180
}

//Now for the distance calculation. It uses a number of trigonometric functions including
//sine, cosine, and arccosine. If you're a math geek, you can look up the formulas and research the Spherical Law of
//Cosines to understand how this works. Mars isn't a perfect sphere, but this formula
//achieves a "good enough" approximation for our purposes:

// distance calculation using the spherical Law of cosines
func (w world) distance(p1, p2 location) float64 {
	s1, c1 := math.Sincos(rad(p1.lat))
	s2, c2 := math.Sincos(rad(p2.lat))
	clong := math.Cos(rad(p1.long - p2.long))
	return w.radius * math.Acos(s1*s2+c1*c2*clong)
}

func main() {
	//Speaking of results, to see distance in action, declare some locations and use the mars vari
	//able declared earlier
	spirit := location{-14.5684, 175.472636}
	opportunity := location{-1.9462, 354.4734}
	dist := mars.distance(spirit, opportunity)
	fmt.Printf("%.2f km\n", dist)
}
