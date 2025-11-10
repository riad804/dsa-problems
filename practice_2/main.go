package main

import "fmt"

func main() {
	n := int32(6)

	for i := int32(0); i < n; i++ {
		for j := int32(1); j < n-i; j++ {
			fmt.Print(" ")

		}
		for k := int32(0); k <= i; k++ {
			fmt.Print("#")
		}
		fmt.Println(" ")
	}
}
