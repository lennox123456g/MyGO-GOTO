// Average temperature map
package main

import "fmt"

func main() {
	temperature := map[string]int{
		"Earth": 15, //composite literals are key value pairs for maps
		"Mars":  -65,
	}

	temp := temperature["Earth"]
	fmt.Printf("On average the earth is %vº C.\n", temp)

	temperature["Earth"] = 16 //A little climate change
	temperature["Venus"] = 464
	fmt.Println(temperature)
}
