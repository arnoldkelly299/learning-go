package main

import "fmt"

func forwd() {

	//arrays in go
	//so we have to declare the amount of data we want declared before declaring
	//in this case we want just 3 int and we can go beyond that unless we change
	// the amount we want to declare
	//then if we want to print the lenght of the array we just put for example in this case len(ages)

	var ages [3]int = [3]int{25, 67, 99}

	//then a short way to do arrays is this

	var agesS = [5]int{6, 90, 7, 9, 8}

	//another shorter shorter way (we will demostrate with string this time)
	box := [4]string{"love", "justice", "mercy", "power"}

	box[1] = "hope"
	fmt.Println(ages, len(ages))
	fmt.Println(agesS, len(agesS))
	fmt.Println(box, len(box))

	//SLICES (KIND of like a subset of array in GO)

	var scores = []int{10, 30, 40, 60}

	//the above is a simple slice (without a specified lenght of numbers)

	//now supposing we want to replace an index in the slices (as with the arrays too), we can do the below

	scores[2] = 22

	// if we want to append (meaning, add new values to the slices), we do the below note: we cant append arrays

	scores = append(scores, 90)

	fmt.Println(scores)

	//SLICE RANGES

}
