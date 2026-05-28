package main

import (
	"fmt"
	"math"
)

const EPSILON = 0.01

func equal(a, b float64) bool {
	return math.Abs(a-b) <= EPSILON*math.Max(math.Abs(a), math.Abs(b))
}

func main() {
	var a, b, c float64

	fmt.Print("Input sisi a b c: ")
	fmt.Scan(&a, &b, &c)

	if a <= 0 || b <= 0 || c <= 0 {
		fmt.Println("No triangle can be built")
		return
	}

	if a > b {
		a, b = b, a
	}
	if b > c {
		b, c = c, b
	}
	if a > b {
		a, b = b, a
	}

	if c >= a+b || equal(c, a+b) {
		fmt.Println("No triangle can be built")
		return
	}

	if equal(a, b) && equal(b, c) {
		fmt.Println("Equilateral Triangle")
		return
	}

	if equal(c*c, a*a+b*b) {
		fmt.Println("Right Angle Triangle")
		return
	}

	if equal(a, b) || equal(b, c) || equal(a, c) {
		fmt.Println("Isosceles Triangle")
		return
	}
	
	fmt.Println("Scalene Triangle")
}