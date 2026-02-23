// You can even declare and invoke an anonymous function in one step,
package main

import "fmt"

func main() {
	func() { //Declares an anonymous function to a variable
		fmt.Println("Functions anonymous")
	}() //NOTE THESE LAST PARENTHESIS THAT INVOKE THE FUNCTION
}
