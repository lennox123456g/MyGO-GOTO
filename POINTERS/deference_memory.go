//Deference operator

package main

import "fmt"

func main() {
	answer := 42
	fmt.Println(&answer) //prints the memory address
	//which is a hexadecimal number
	//this is the location in memory where the value 42 is stored

	//Deferencing
	adress := &answer
	fmt.Println((*adress))

}
