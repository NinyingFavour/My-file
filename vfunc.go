package main

import "fmt"

func mul(nums ...int) {
	fmt.Print(nums, " ")
	total := 1

	for _, num := range nums {
		total *= num
	}
	fmt.Println(total)
}

func div(c, d int) int {
	if d == 0 {
		fmt.Println("invalid")
		return 0
	}
	return c / d
}
 mul(1,2)


func main() {

	fmt.Println("hello world")
}
