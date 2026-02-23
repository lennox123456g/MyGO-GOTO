//A set is a collection similar to an array, except that each element is guaranteed to occur
//only once. Go doesn’t provide a set collection, but you can always improvise by using a
//map, as shown in the following listing. The value isn’t important, but true is convenient
//for checking set membership. If a temperature is present in the map and it has a value of
//true, it’s a member of the set

package main

import "fmt"

func main() {
	var temperatures = []float64{
		-28.0, 32.0, -31.0, -29.0, -23.0, -29.0, -28.0, -33.0,
	}
	set := make(map[float64]bool) ///make a map with boolean values

	for _, t := range temperatures {
		set[t] = true
	}
	if set[-28.0] {
		fmt.Println("set member")
	}

	fmt.Println(set)
}
