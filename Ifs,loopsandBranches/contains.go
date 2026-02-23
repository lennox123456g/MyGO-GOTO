// A function that returns a Boolenan value
// check whether the command vriable conains  text outside
package main

import ( //libraries
	"fmt"
	"strings"
)

func main() {
	fmt.Println("You find yourself in a deemly lit cavern.")
	var command = "walk outside"
	var exit = strings.Contains(command, "outside") //using the contains function in the strings library
	fmt.Println("You leave the cave:", exit)
}
