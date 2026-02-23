// Declaring variables on same line and in a group
package main

func main() {
	//On different lines
	var distance = 56000000
	var speed = 100800

	//or  in a group
	var (
		distances = 56000000
		speeds    = 100800
	)

	//on a same line
	var distanced, speedy = 56000000, 100800

}
