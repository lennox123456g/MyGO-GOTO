//Fortunately you can group related fields together with structures and composition. The
//following listing defines a report structure composed of structures for temperature and
//location.

package main

import "fmt"

type report struct {
	sol         int
	temperature temperature
	location    location //the temperature field is a structure of type temperatuire
}

type temperature struct {
	high, low celsius
}

type location struct {
	lat, long float64
}

type celsius float64

//With these types defined, a weather report is built up from location and temperature
//data as follows:
func main() {
	bradbury := location{-4.5895, 137.4417}
	t := temperature{high: -1.0, low: -78.0}
	report := report{sol: 15, temperature: t, location: bradbury}
	fmt.Printf("%+v\n", report)
	fmt.Printf("a bamy %v C\n", report.temperature.high)
}
