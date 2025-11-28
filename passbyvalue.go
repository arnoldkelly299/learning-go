package main

// this is to illustrate what it means by go is a pass by value language
import (
	"fmt"
)

// so we wrote a function that updates a string or a name
func updateName(x string) string {

	x = "Dog"
	return x
}

//after calling it we expect it to be updated but no it isnt because 1. the function we created is among the group A or non-pointers club {they are: strings, ints, bools, floats, arrays, structs}. 2. We need to do somtn write "return x" which will enforce the value of x is given or updated to the original rather than just the changed copy and two we need to change or give the name another value to equate it, which will be (the parsed function) : "name = updateName(name)"

func run() {

	name := "cow"

	name = updateName(name)
	fmt.Println(name)

	b()
}

// for group B or Pointers wrapped values {Slices, Maps, Functions}

//so we will create a function for map that update map

// (somtn i did as a side quest: looped the updated menu)
func updateMenu(p map[string]float64) {
	p["Dog meat"] = 100.99

}

func b() {

	menut := map[string]float64{
		"red meat":     50.89,
		"chicken meat": 30.89,
		"game meat":    90.89,
		"lean meat":    60.89,
	}

	// fmt.Println(menut["red meat"])

	updateMenu(menut)

	fmt.Println(menut)

}

// //(somtn i did as a side quest: looped the updated menu)
// func updateMenu(p map[string]float64) map[string]float64 {
// 	p["Dog meat"] = 100.99
// 	return p
// }

// func b() {

// 	menut := map[string]float64{
// 		"red meat":     50.89,
// 		"chicken meat": 30.89,
// 		"game meat":    90.89,
// 		"lean meat":    60.89,
// 	}

// 	// fmt.Println(menut)
// 	// fmt.Println(menut["red meat"])

// 	for o, i := range updateMenu(menut) {
// 		fmt.Println(o, "+", i)
// 	}
// 	menut = updateMenu(menut)
// }
