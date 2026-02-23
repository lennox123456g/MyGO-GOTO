// The new stardate function in listing 24.9 continues to operate on Earth dates because the
// time.Time type in the standard library satisfies the stardater interface. Interfaces in Go are
// satisfied implicitly, which is especially helpful when working with code you didn’t write.
package main

import (
	"fmt"
	"time"
)

type stardaters interface {
	YearDay() int
	Hour() int
}

// stardate returns a fictional measure of time.
func stardatees(t stardaters) float64 {
	doy := float64(t.YearDay())
	h := float64(t.Hour()) / 24.0
	return 1000 + doy + h
}

//expanding the stardater with sol type that satisfies the interface with methods YearDay and Hour

type sol int

func (s sol) YearDay() int {
	return int(s % 668)
}

func (s sol) Hour() int {
	return 0
}

//Now the stardate function operates on both Earth dates and Martian sols, as shown in
//the next listing.

func main() {
	day := time.Date(2012, 8, 6, 5, 17, 0, 0, time.UTC)
	fmt.Printf("%.1f Curiosity has landed\n", stardatees(day))
	s := sol(1422)
	fmt.Printf("%.1f Happy Birthday", stardatees(s))
}
