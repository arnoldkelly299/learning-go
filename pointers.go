package main

import "fmt"

func updateN(x string) {

	x = "wedge"
}

func act() {

	//these belw are for pointers
	name := "tifa"

	updateN(name)
	fmt.Println("memory address of name is: ", &name)

	m := &name
	fmt.Println("memory address of m is: ", m)
	fmt.Println("memory address value is: ", *m)
	fmt.Println(name)

}
