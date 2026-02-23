// The celsius type is a unique type, not a type alias
// If you try to use it with a float64, you’ll get a mismatched types error:
package main

func main() {

	type celsius float64
	const degrees = 20
	var temperature celsius = degrees
	temperature += 10

	//THe Error
	var warmUp float64 = 10
	temperature += celsius(warmUp) //nvalid operation: mismatched types so an error

	//To add warmUp, it must first be converted to the celsius type. This version works:
	//var warmUp float64 = 10
	//temperature += celsius(warmUp)
}

//Types also cant be mixed ,not even by addition
