//The decimal method in the  coordinate.go listing will convert a DMS coordinate to decimal degrees

package main

import "fmt"

type coordinate struct {
	d, m, s float64
	h       rune
}

//deciomal converts a d/m/s coordinate to decimal degrees

func (c coordinate) decimal() float64 {
	sign := 1.0
	switch c.h {
	case 'S', 'W', 's', 'w':
		sign = -1
	}
	return sign * (c.d + c.m/60 + c.s/3600)
}

func main() {

	//Now you can provide coordinates in the friendly DMS format and convert them to
	// decimal degrees to perform calculations:
	// Bradbury Landing: 4º35'22.2" S, 137º26'30.1" E
	lat := coordinate{4, 35, 22.2, 'S'}
	long := coordinate{137, 26, 30.12, 'E'}
	fmt.Println(lat.decimal(), long.decimal())
}
