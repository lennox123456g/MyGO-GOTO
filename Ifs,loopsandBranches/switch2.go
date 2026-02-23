//NOTE
//You can also use the switch statement with numbers.
//Or you can use the switch statement with conditions for each case, much like using
//if…else. One unique feature of switch is the fallthrough keyword, which is used to execute
//the body of the next case, as shown in the next listing.

package main

import (
	"fmt"
)

func main() {
	var room = "lake"
	switch {
	case room == "cave":
		fmt.Println("You find yourself in a dimly lit cavern")

	case room == "lake":
		fmt.Println("The ice seems solid enough.")
		fallthrough //falls through the next case
	case room == "underwater":
		fmt.Println("The water is freezing cold.")
	}

}
