// A countdown loop
package main

import (
	"fmt"
	"time"
)

func main() {
	var count = 10  //Declaring and intialising count
	for count > 0 { //A condition
		fmt.Println(count) //print count
		time.Sleep(time.Second)
		count-- //Decrements count oherwise it will loop over
	}
	fmt.Println("Lintoff!")
}
