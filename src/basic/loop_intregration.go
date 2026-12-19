package basic

import (
	"fmt"
	"math"
	"strings"
)

func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}
func pow(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v < lim {
		return v
	}
	return lim
}

func ImplementLoop() {
	sum := 0
	for i := 0; i < 10; i++ {
		sum += i
		fmt.Printf("sum: %d \n", i)
	}
	fmt.Println(sum)

	x := 1
	for x < 10 {
		fmt.Printf("x: %d \n", x)
		x += x
	}
	fmt.Println(x)

	fmt.Println(sqrt(2), sqrt(-4))

	fmt.Println(
		pow(3, 2, 10),
		pow(3, 3, 20),
	)

	var name string
	fmt.Print("Enter an OS (darwin, linux, windows): ")
	fmt.Scanln(&name)

	switch strings.ToLower(name) {
	case "darwin":
		fmt.Println("You entered macOS.")
	case "linux":
		fmt.Println("You entered Linux.")
	case "windows":
		fmt.Println("You entered Windows.")
	default:
		fmt.Printf("You entered: %s\n", name)
	}
}
