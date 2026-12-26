package main

import "fmt"

func main() {
	level := 2.0

	if level >= 2.0 {
		fmt.Println("HIGH LEVEL")
	} else if level < 0.5 {
		fmt.Println("LOW LEVEL")
	} else {
		fmt.Println("LEVEL OK")
	}
}
