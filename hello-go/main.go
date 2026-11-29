// Command hello-go prints a greeting with the author's name and today's date.
package main

import (
	"fmt"
	"time"
)

func main() {
	name := "Lokesh Chauhan"
	today := time.Now().Format("Monday, 02 January 2006")

	fmt.Printf("Hello, I'm %s!\n", name)
	fmt.Printf("Today is %s.\n", today)
}
