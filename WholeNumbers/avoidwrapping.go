//On Unix-based operating systems, time is represented as the number of seconds since
//January 1, 1970 UTC (Coordinated Universal Time). In the year 2038, the number of sec
//onds since January 1, 1970 will exceed two billion, the capacity of an int32.
//Thankfully, int64 can support dates well beyond 2038. This is a situation where int32 or
//int simply won’t do. Only the int64 and uint64 integer types are able to store numbers
//well beyond two billion on all platforms.
//The code in listing 7.5 uses the Unix function from the time package. It accepts two int64
//parameters, corresponding to the number of seconds and the number of nanoseconds
//since January 1, 1970. Using a suitably large value (over 12 billion) demonstrates that
//dates beyond 2038 work just fine in Go.

package main

//

import (
	"fmt"
	"time"
)

func main() {

	future := time.Unix(12622780800, 0)
	fmt.Println(future)

}
