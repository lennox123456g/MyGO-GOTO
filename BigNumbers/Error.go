//As big as 64-bit integers are, there’s something bigger: space. The Andromeda Galaxy is
//24 quintillion (1018) kilometers away. Even the largest unsigned integer (uint64) can only
//contain numbers up to 18 quintillion. Attempting to declare a variable beyond 18 quin
//tillion reports an overflow error:

package main

import "fmt"

//

func main() {
	var distance uint64 = 24e18
	fmt.Println(distance)

}
