package main

import "fmt"

func main() {
	act()
	// run()
	// geo()
	// candb()
	// loops()
	// forwd()
	// // next()
	// // body()
	// libaries()
	// major()
	// sayGreeting("kelly")
	// sayBye("Kelly")
	// cycleNmes([]string{"Sir", "Ma'am", "Ayoola", "Tomisin", "Michael", "Keren"}, sayGreeting, sayBye)
	// cycleNmes([]string{"Steve", "Nelly", "Raechel"}, sayGreeting, sayBye)
	// fn1, fn2 := getInitials("Kelly Arnold")
	// fmt.Println(fn1, fn2)
	// fn3, fn4 := getInitials("Somto Arnold")
	// fmt.Println(fn3, fn4)
	// fn5, fn6 := getInitials("Keren Arnold")
	// fmt.Println(fn5, fn6)
	// fn7, fn8 := getInitials("Kahlid")
	// fmt.Println(fn7, fn8)
}

func body() {

	//strings declation ways
	//1st way ... putting the data type(the conventional way)
	var nameOne string = "mario,"

	//2nd way ... without putting the data type
	var nameTwo = "cow,"

	//stil the sameway for any datatype you want to declare
	var nameFour = 67

	//then just incase not ready to declare the variables,
	//  ...can put the type you want attached to the container and declare later
	var nameThree string

	//print function ... it only prints whats above it
	// ...if you declared anything below it ...have to rewrite the print function again
	//... it prints all in hierachy
	fmt.Println(nameOne, nameTwo, nameThree, nameFour)
	//you can use the same continer name just make sure the data type you declare this
	//...time around tallys with the data type you used with the container to declare originally
	nameOne = "love,"
	//remember the string above for nameThree? .. now we put it to use
	nameThree = "try again."

	fmt.Println(nameOne, nameTwo, nameThree, nameFour)
	//another shorter faster easier way to declare any data types at all anything at all ... so sweet
	//note: but to use this quick fast way... it must always be IN a function..
	//so it cant be used OUTSIDE a function
	kellyArnold := "kelly was born 10-03-2004,"
	accountBalance := 500000
	var pin int = 4321
	fmt.Println(kellyArnold, accountBalance, pin)

	//bits & memory of intergers

	//int8 is 8bits which means we can only declare numbers from -128 to +127
	var testO int8 = 25

	//int16 is 16bits which means we can only declare numbers from -32768 to +32767
	var testT int16 = 258

	//int32 is 32bits which means we can only declare numbers from -2147483648 to +2147483647
	var testTh int32 = 427677

	//int64 is 64bits which means we can only declare numbers from -9223372036854775808 to +9223372036854775807

	var testF int64 = 922337203685477
	//UINT means we cant declare a number with minus or cant declare a negative number
	//and note : it also has its bits with range of numbers higher than the normal ints bits
	//and without the negative numbers.. go check GOLANG documentation for the Uints BITS

	var testD uint = 89
	var testE uint8 = 225

	fmt.Println(testO, testT, testTh, testF, testD, testE)

	//instead of "double" in dart go uses "float" to declare decimal numbers

	//it uses a default bits this time around 32 or 64 .. we choose 64 is waaaay higher in range so its best
	var tesFi float32 = -78.0
	var testSi float64 = 65477777777777777.98
	fmt.Println(tesFi, testSi)
}
