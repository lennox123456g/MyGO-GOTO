package main

import (
	"fmt"
)

func main() {
	PiggyBank := 0.0 //Declaring the variable

	for i := 0; i < 11; i++ {
		PiggyBank += 0.1

	}
	fmt.Println((PiggyBank))
}
