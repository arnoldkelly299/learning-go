package main

import "fmt"

//different ways of looping values of different data types

func loops() {

	// x := 18
	// if x >= 18 {
	// 	fmt.Println("You may proceed!")
	// } else {
	// 	fmt.Println("You are restricted")
	// }
	//a simple for loop one way
	x := 0
	for x < 5 {
		fmt.Println("value of x is:", x)
		x++
	}
	//another way
	for i := 0; i < 5; i++ {
		fmt.Println("value of i is:", i)
	}

	//try looping through an array (and even slices) strings
	classrooms := [6]string{"jss1", "jss2", "jss3", "sss1", "sss2", "sss3"}

	for c := 0; c < len(classrooms); c++ {
		fmt.Println(classrooms[c])
	}
	//another method (mostly used in either arrays or slices _range method)
	for index, value := range classrooms {
		fmt.Printf("the classes available at index %v is: %v \n", index, value)
	}
	//because simply deleting "value" or "index" (if one wants to use either and forgoe the other) wont work so we do it like this below
	for _, value := range classrooms {
		fmt.Printf("the classes available is(are): %v \n", value)
	}
}
