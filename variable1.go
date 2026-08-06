package main

import "fmt"

func main(){

var age int = 20
var name = "Ransom"
var height float64 = 1.78
var student bool = true
var grade int64 = 'A'

fmt.Printf("Age: %d\n", age)
fmt.Printf("Name: %s\n", name)
fmt.Printf("Height: %v\n", height)
fmt.Printf("Student: %v\n", student)
fmt.Printf("Grade: %v\n", grade)


fmt.Printf("Age: %T\n", age)
fmt.Printf("Name: %T\n", name)
fmt.Printf("Height: %T\n", height)
fmt.Printf("Student: %T\n", student)
fmt.Printf("Grade: %T\n", grade)
}