// The new stardate function in listing 24.9 continues to operate on Earth dates because the
// time.Time type in the standard library satisfies the stardater interface. Interfaces in Go are
package main

type stardater interface {
	YearDay() int
	Hour() int
}

// stardate returns a fictional measure of time.
func stardates(t stardater) float64 {
	doy := float64(t.YearDay())
	h := float64(t.Hour()) / 24.0
	return 1000 + doy + h
}
