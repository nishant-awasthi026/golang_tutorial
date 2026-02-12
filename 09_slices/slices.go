package main

import (
	"crypto/x509"
	"fmt"
)

func main() {
	//slice -> dynamic
	//most used construct in go
	// usefull methods

	//declare slices
	var nums []int //uninitialsed slice is nil
	fmt.Println("length of nums: ",len(nums),"\nIs It Nil: ",nums== nil)

	//make (datatype, size, capacity{default=size})
	//var nums = make([]int,2) op: [0 0]

	//empty slice
	//nums :=[]int{}

	//append
	nums = append(nums, 1)

	//copy fun
	var nums2 = make([]int,len(nums))
	//nums2 = []
	copy(nums2,nums) //destination and reference

	//slice operator
	//nums[0:2] from 0 to 1 index
	//nums[:-1] reverse

	//slices.Equal(n1,n2) ->return bool

	//2d slices
	//var nums=[][]int {},{}
}
