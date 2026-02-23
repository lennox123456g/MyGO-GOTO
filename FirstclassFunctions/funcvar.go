package main

import "fmt"

func main() {
	f := func(message string) { //Assigns an anonymous function to a variable
		fmt.Println(message)
	}

	f("Go to the party") //Prints this
}
