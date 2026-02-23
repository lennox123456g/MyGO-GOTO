//Pointers in Go adopt the well-established syntax used by C. There are two symbols to be
//aware of, the ampersand (&) and the asterisk (*), though the asterisk serves a dual pur
//pose, as you’ll soon see.
//The address operator, represented by an ampersand, determines the address of a variable
//in memory. Variables store their values in a computer’s RAM, and the location where a
//value is stored is known as its memory address.

package main

import "fmt"

func main() {
	answer := 42
	fmt.Println(&answer)
}
