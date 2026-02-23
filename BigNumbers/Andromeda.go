package main

import (
	"fmt"
	"math/big"
)

//

func main() {
	//Opting to use big.Int requires that you use it for everything in your equation, even the
	//constants you had before. The NewInt function takes an int64 and returns a big.Int:

	lightspeed := big.NewInt(299792)
	secondsPerDay := big.NewInt(86400)

	//NewInt isn’t going to help for a number like 24 quintillion. It won’t fit in an int64, so
	//instead you can create a big.Int from a string:

	distance := new(big.Int)
	distance.SetString("24000000000000000000", 10)
	//After creating a new big.Int, set its value to 24 quintillion by calling the SetString method.
	//The number 24 quintillion is in base 10 (decimal), so the second argument is 10.
	fmt.Println("Andromeda Galaxy is", distance, "km away")

	//With all the values in place, the Div method performs the necessary division so the result
	//can be displayed, as shown in the following listing.
	seconds := new(big.Int)
	seconds.Div(distance, lightspeed)

	days := new(big.Int)
	days.Div(seconds, secondsPerDay)

	fmt.Println("That is", days, "days of travel at light speed.")

}
