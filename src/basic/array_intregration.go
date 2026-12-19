package basic

import (
	"fmt"
	"strings"
)

func ArrayImplementation() {

	names := [4]string{
		"John",
		"Paul",
		"George",
		"Ringo",
	}

	fmt.Println("names: ", names)

	a := names[0:2]
	b := names[1:3]
	fmt.Println("a, b: ", a, b)

	b[0] = "XXX"
	fmt.Println("a, b: ", a, b)
	fmt.Println("names: ", names)

	s := []struct {
		i int
		b bool
	}{
		{2, true},
		{3, false},
	}

	fmt.Println("s: ", s)

	board := [][]string{
		[]string{"_", "_", "_"},
		[]string{"_", "_", "_"},
		[]string{"_", "_", "_"},
	}

	// The players take turns.
	board[0][0] = "X"
	board[2][2] = "O"
	board[1][2] = "X"
	board[1][0] = "O"
	board[0][2] = "X"

	for i := 0; i < len(board); i++ {
		fmt.Printf("%s\n", strings.Join(board[i], " "))
	}
}
