package main

import (
	"fmt"
)

// single arguments
func sayGreeting(n string) {
	fmt.Printf("Goodday %v! \n", n)

}

func sayBye(n string) {
	fmt.Printf("Goodbye %v, thanks for banking with us!\n", n)

}

//multple arguments

func cycleNmes(n []string, f func(string), j func(string)) {
	for _, v := range n {
		f(v)
	}

	for _, v := range n {
		j(v)
	}
}

// func multNames(n int) {

// }
