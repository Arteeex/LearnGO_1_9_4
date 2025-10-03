package main

import (
	"fmt"
)

func main() {

	var X int

	fmt.Scan(&X)

	first := X / 100
	two := (X % 100) / 10
	three := (X % 100) % 10

	if first != two && two != three && first != three {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}

}
