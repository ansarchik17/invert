package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4, 5}
	result := InvertNumbers(numbers)
	fmt.Println(result)
}

func InvertNumbers(arr []int) []int {
	for i := 0; i < len(arr); i++ {
		arr[i] = -arr[i]
	}
	return arr
}
