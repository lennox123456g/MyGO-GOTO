//To alphabetize the planets, the following listing converts planets to the sort.StringSlice
//type and then calls the Sort method.

package main

import (
	"fmt"
	"sort"
)

func main() {
	planets := []string{
		"Mercury", "Venus", "Earth", "Mars",
		"Jupiter", "Saturn", "Uranus", "Neptune",
	}
	sort.StringSlice(planets).Sort()
	fmt.Println(planets)
}

//To make it even simpler, the sort package has a Strings helper function that performs the
//type conversion and calls the Sort method for you:
//sort.Strings(planets)
