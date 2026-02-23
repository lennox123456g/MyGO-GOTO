// uses if and else if to display a description for each of three rooms: cave, entrance, and mountain
package main

import (
	"fmt"
)

func main() {
	var room = "cave"
	if room == "cave" {
		fmt.Println("You find yourself in a deemly lit cavern")
	} else if room == "entrance" {
		fmt.Println("There is a cavern entrance here and a path to the East")
	} else if room == "mountain" {
		fmt.Println("There is a cliff here.A path leads West down the mountain")
	} else {
		fmt.Println("Everything is white")
	}
}
