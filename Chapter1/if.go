package main

import (
	"fmt"
)

func main() {
	var command = "go east"
	if command == "go east" { //if command is equal to go east
		fmt.Println("You head furthr up the mountain")
	} else if command == "go inside" { //oherwise
		fmt.Println("You renter the cave where you live out the rest of your life")
	} else { //or if anything else
		fmt.Println("Didnt quite get that")
	}
}

//if  to else if to else
