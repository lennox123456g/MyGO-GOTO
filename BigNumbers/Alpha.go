package main

//

import (
	"fmt"
)

func main() {
	const lightspeed = 299792 //km/s

	const secondPerDay = 86400

	var distance int64 = 41.3e2

	fmt.Println("Alpha Centauri is", distance, "km away.")

	days := distance / lightspeed / secondPerDay

	fmt.Println("That is", days, "days of travel at lightspeed")

}
