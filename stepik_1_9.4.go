package main

import (
	"fmt"
)

func main() {

	var lucky int

	fmt.Scan(&lucky) // На ввод подается 6-ти значное число

	a := lucky / 100000
	b := (lucky / 10000) % 10
	c := (lucky / 1000) % 10
	d := (lucky / 100) % 10
	e := (lucky / 10) % 10
	j := lucky % 10

	//fmt.Println(a, b, c, d, e, j)
	switch {
	case (a + b + c) == (d + e + j):
		fmt.Println("YES")
	default:
		fmt.Println("NO")
	}
}
