package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	var count = 10 //the number i want

	for count > 0 {
		fmt.Println(count)
		time.Sleep(time.Second) //Keep ccounting untill
		if rand.Intn(100) == 0 {
			break
		}
		count--
	}
	if count == 0 {
		fmt.Println("Lintoff!")
	} else {
		fmt.Println("Launch failed")
	}
}
