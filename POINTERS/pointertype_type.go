package main

//pointer of type *int
import "fmt"

func main() {
	answer := 42
	adress := &answer
	fmt.Printf("adress is a %T\n", adress) //prints the memory address

}
