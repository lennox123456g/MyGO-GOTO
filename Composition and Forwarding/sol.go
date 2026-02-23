package main

import "fmt"

type sol int

type location struct {
	lat, long float64
}

type temperature struct {
	high, low celsius
}

type celsius float64

type report struct {
	sol
	location
	temperature
}

//Any methods declared on the sol type can be accessed through the sol field or through
//the report type:
func (s sol) days(s2 sol) int {
	days := int(s2 - s)
	if days < 0 {
		days = -days
	}
	return days
}

func main() {
	report := report{sol: 15}
	fmt.Println(report.sol.days(1446))
	fmt.Println(report.days(1446))
}
