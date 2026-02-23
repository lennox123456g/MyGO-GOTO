package main

import (
	"fmt"
	"time"
)

// stardate returns a fictional measure of time for a given date
func stardate(t time.Time) float64 {
	doy := float64(t.YearDay())
	h := float64(t.Hour())
	return 1000 + doy + h
}

func main() {
	day := time.Date(2012, 8, 6, 5, 17, 0, 0, time.UTC)
	fmt.Println("%.1f Curiosity has landed\n", stardate(day))
}

//The new stardate function in listing 24.9 continues to operate on Earth dates because the
//time.Time type in the standard library satisfies the stardater interface. Interfaces in Go are
