package basic

import (
	"fmt"
)

func add(x int, y int) int {
	return x + y
}

func swap(x, y string) (string, string) {
	return y, x
}
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func Show() {
	var isAdmin bool
	var age int
	var i, j int = 1, 2
	k := 3

	fmt.Println("Hello, World")
	fmt.Printf("isAdmin: %t, age: %d \n", isAdmin, age)
	fmt.Println(add(10, 20))
	a, b := swap("Hello", "world")
	fmt.Println(a, b)
	fmt.Println(split(17))
	fmt.Println(i, j)
	fmt.Println(k)
}
