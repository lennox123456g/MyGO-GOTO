package main

import (
	"fmt"
	"math/rand"
)

var era = "AD " //era is available throughout the package

func main() {
	year := 2018 //era and year are in scope

	switch month := rand.Intn(12) + 1; month {
	case 2:
		day := rand.Intn(28) + 1 //era ,year , month and day are in scope
		fmt.Println(era, year, month, day)
	case 4, 6, 9, 11:
		day := rand.Intn(30) + 1
		fmt.Println(era, year, month, day)
	default:
		day := rand.Intn(31) + 1
		fmt.Println(era, year, month)
	} //month and day are out of scope
} //year is nolonder in scope

//NOTE

//It’s not possible to declare a variable with var immediately after the if, switch, or
//for keywords. Without short declaration, num would need to be declared before the if/switch statement,
//so num would remain in scope beyond the end of if/switch.
