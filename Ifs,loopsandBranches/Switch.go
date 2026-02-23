//We use Switch when comparing one value to several others

package main

import (
	"fmt"
)

func main() {
	fmt.Println("There is a cavern entrace here and a path to the East")
	var command = "go inside"

	switch command { //compares cases to command
	case "go east":
		fmt.Println("You head up the mountain")
	case "enter cave", "go inside": //A comma separated list of possible values
		fmt.Println("You find yourself in a dimly lit cavern")
	case "read sign":
		fmt.Println("The sign reads 'No minors.")
	default:
		fmt.Println("Didnt Quite get that")
	}
}
