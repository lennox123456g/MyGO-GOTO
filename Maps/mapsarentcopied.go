//When the delete built-in function removes an element from the map, both planets and
//planetsMarkII are impacted by the change. If you pass a map to a function or method, it
//may alter the contents of the map. This behavior is similar to multiple slices that point to
//the same underlying array//

package main

import "fmt"

func main() {
	planets := map[string]string{
		"Earth": "Sector ZZ9", //composite literals are key value pairs for maps
		"Mars":  "Sector ZZ9",
	}

	planetsMarkII := planets
	planets["Earth"] = "whoops"
	fmt.Println(planets)
	fmt.Println(planetsMarkII)

	delete(planets, "Earth")
	fmt.Println(planetsMarkII)
}
