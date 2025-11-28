package main

import (
	"fmt"
	"sort"
	"strings"
)

func major() {

	anotherlib()
	libaries()
}

func libaries() {

	greet := "Good day friend!"

	fmt.Println(greet)
	fmt.Println(strings.Contains(greet, "day"))
	fmt.Println(strings.ReplaceAll(greet, "friend", "chief"))
	fmt.Println(strings.ToUpper(greet))
	fmt.Println(strings.Index(greet, "oo"))
	fmt.Println(strings.Split(greet, " "))
}

func anotherlib() {

	ages := []int{35, 66, 78, 99, 80, 36, 89}

	sort.Ints(ages)
	fmt.Println(ages)

	index := sort.SearchInts(ages, 80)
	fmt.Println(index)

	kel := []string{"love", "justice", "mercy", "power", "joy", "peace", "hope"}
	sort.Strings(kel)
	fmt.Println(kel)
	indexs := sort.SearchStrings(kel, "justice")

	fmt.Println(indexs)
}
