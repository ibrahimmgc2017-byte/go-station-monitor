package main

import "fmt"

func main() {
	station := "U11"
	pumps := 3
	level := 2.8

	fmt.Println("Station:", station)
	fmt.Println("Pumps:", pumps)
	fmt.Println("Water level:", level, "m")

	if level >= 2.0 {
		fmt.Println("Status: HIGH LEVEL")
	} else {
		fmt.Println("Status: OK")
	}
}
