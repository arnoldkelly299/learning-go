package main

import "fmt"

func next() {
	age := 19
	name := "Kelly Arnold."

	//print function
	fmt.Print("Hello, ")
	fmt.Print("Dear friend, \n")
	fmt.Print("How are you doing, \n")

	fmt.Println("kelly")
	fmt.Println("his age is:", age)
	fmt.Println("his name is:", name)
	fmt.Println("arnold")
	fmt.Println("BIO-DATA: \n Name:", name, "\n Age: ", age)

	//formated  string(printf thats the method: using the %and any letter which represnt somt eg: %v)
	//format specifiers ... can also find them on golang google documentation
	fmt.Printf("his name is %v and his age is %v \n", name, age)
	fmt.Printf(" his name and his age is are type %T and %T respectively \n", name, age)
	fmt.Printf("you scrored %f points\n", 89.009)
	fmt.Printf("you scrored %0.1f points\n", 89.009)

	//Sprintf (saved formATTED STRINGS or datas ...
	//its stored as a whole printf function and once delare
	//and prnted prints the stored print function's output)

	var testSe = fmt.Sprintf("his name is %v and his age is %v \n", name, age)
	fmt.Print("the saved and returned data is: ", testSe)
}
