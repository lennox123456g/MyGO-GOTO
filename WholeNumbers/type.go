//Inspecting a type the go compiler inferred

package main

import "fmt"

func main() {
	year := 2018
	fmt.Printf("Type %T for %v\n", year, year)
}
