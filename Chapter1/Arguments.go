// Providing a list of arguments
package main

import "fmt"

func main() {
	fmt.Println("My weight on the surface of Mars is", 149.0*0.3783, "lbs, and I would be", 41*365.2425/687, "years old.")

	//Using Printf and using format verb %v,
	fmt.Printf("My weight on the surface of Mars is %v lbs,", 149.0*0.3783)
	fmt.Printf(" and I would be %v years old.\n", 41*365/687)
	fmt.Printf("My Weight on the surface of the %v is %v lbs. \n ", "Earth", 1490.0)
}
