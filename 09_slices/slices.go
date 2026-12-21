package main

import "fmt"

// Slices are nothing but dynamic array
func main() {

	/*
		// unitialized array is nil (null)
		var nums []int
		fmt.Println(nums)
	*/

	// var nums = make([]int, 2, 5) // -> first parameter is the type, 2nd is the size and 3rd is the capacity
	// fmt.Println(cap(nums))       // -> capacity function
	// fmt.Println(nums == nil)

	/*
		make func -> to initialize an array
		capacity-> max no of elements can fit,
			 	   when u append in the slice the
				   capacity will increase automatically.
		* when ever u create a slice keep the size at the time of
		  intialization as 0, because if u put any number beside 0 then
		  it will intialize that many zero in the slice(array)

		var nums = make([]int, 2, 5) -> this will give [0 0]
	*/

	/*
		nums = append(nums, 1)
		nums = append(nums, 2)
		nums = append(nums, 3)
		nums = append(nums, 4)
		nums = append(nums, 5)
		nums = append(nums, 6)
		nums = append(nums, 7)
		nums = append(nums, 8)
		nums = append(nums, 9)
		fmt.Println(nums, cap(nums))
	*/

	// nums :=[]int{}

	/*
		var nums = make([]int, 0, 5)
		nums = append(nums, 2)
		var nums2 = make([]int, len(nums))

		// copy function
		copy(nums2, nums)

		fmt.Println(nums, nums2)
	*/

	/*
		Note: if the source slice's length is 0 then it wouldn't copy
		if u have copied before adding or appending element in the source slice
	*/

	// slice operator

	/*
		var nums = []int{1, 2, 3}
		fmt.Println(nums[0:2]) // -> this will give the all the values from 0 before 2 as the end index is not included
		fmt.Println(nums[:2])  // -> only end index given it will start from the fisrt index
		fmt.Println(nums[1:])  // -> only start index is given it will go till end and since end
							   // index is not give it will go till the end of the slices
	*/

	// slices(package)
	/*
		var nums = []int{1, 2, 3}
		var nums2 = []int{1, 2, 4}
		fmt.Println(slices.Equal(nums, nums2))
	*/

	// 2d slices

	var nums = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(nums)

}
