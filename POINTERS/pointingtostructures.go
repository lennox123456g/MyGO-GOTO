//Pointers are frequently used with structures. As such, the Go language designers chose 
//to provide a few ergonomic amenities for pointers to structures.
//Unlike strings and numbers, composite literals can be prefixed with an address opera
//tor. In the following listing, the timmy variable holds a memory address pointing to a 
//person structure.


//Person structure
package main

import "fmt"

type person struct{
	name, superpower string
	age int
}

timmy = &person{
	name: "Timothy"
	age: 10
}
//(*timmy).superpower. is not the best way
func main(){
	fmt.Println((*timmy).superpower)
}

