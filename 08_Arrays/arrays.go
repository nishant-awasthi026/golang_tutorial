package main

import "fmt"

func main() {
	//var nums [4]int //declare 
	// array [0 0 0 0]
	// array [false false false false]
	// array [empty]
	//arrays in go, they are zeroed type

	//declare with values
	nums := [3]int{1,2,3}

	fmt.Println(len(nums),nums) //array length
}