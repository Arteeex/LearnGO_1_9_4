package main

import (
	"fmt"
)

func main() {

	var X int

	fmt.Scan(&X)

	if X <= 9 {
		fmt.Println(X / 1)
	} else if X > 9 && X < 100 {
		fmt.Println(X / 10)
	} else if X > 99 && X < 1000 {
		fmt.Println(X / 100)
	} else if X > 999 && X < 10000 {
		fmt.Println(X / 1000)
	} else if X == 10000 {
		fmt.Println(X / 10000)
	}
}
