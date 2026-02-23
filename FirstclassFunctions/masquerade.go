package main

import "fmt"

var f = func() { //Assigns an anonymous function to a variable
	fmt.Println("Dress up for the Masquerade.")
}

func main() {
	f() //function call
}
