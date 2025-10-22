package main

import (
	"fmt"
	"math"
)

func Sqrt(x float64) float64 {
	z := 1.0
	diff := 1.0
	i := 1
	for diff > 0.0000001 {
		next := z - (z*z - x) / (2 * z)
		diff = math.Abs(next - z)
		z = next
		i++
		fmt.Print("loop ", i, ": ", z, "\n")
	}	
	return z
}

func main() {
	fmt.Println(Sqrt(16))
}