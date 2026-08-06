package main

	

import "fmt"

	

func main() {
   for i := 1; i <= 100; i++{ // a loop that runs 100 times 
	if i%3 == 0 && i%5 == 0 { // the && works as the AND logic while the % is a condition statment which means is i divisible by 3 or 5
		fmt.Println("FizzBuzz")
	}else if i%3 == 0 {
		fmt.Println("fizz")
	}else if i%5 == 0{
		fmt.Println("Buzz")
	}else {
		fmt.Println(i)
	}
   }
}