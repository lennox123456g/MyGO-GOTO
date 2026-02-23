//As you can see, floating-point isn’t the best choice for representing money. One alterna
//tive is to store the number of cents with an integer type, which is covered in the next lesson.

// 64 bit vs 32 bit floating point
package main

import (
	"fmt"
)

func main() {
	third := 1.0 / 3.0
	fmt.Println(third + third + third)
	piggyBank := 0.1
	piggyBank += 0.2
	fmt.Println(piggyBank)
}
