package main

import (
	// "fmt"
	"math"
)

func furthestDistanceFromOrigin(moves string) int {
	L, R, B := 0, 0, 0
	for _, m := range moves {
		if m == 'L' {
			L++
		} else if m == 'R' {
			R++
		} else {
			B++
		}
	}
	return int(math.Abs(float64(L-R))) + B
}

// func main() {
// 	moves := "_R__LL_"
// 	result := furthestDistanceFromOrigin(moves)
// 	fmt.Println(result) // Output: 2
// }
