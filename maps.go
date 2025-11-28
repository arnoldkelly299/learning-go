package main

import "fmt"

func geo() {

	//so for maps the key and value can be of different data types but all the keys and all the values must be of the same data types respectively

	menu := map[string]float64{
		"biscuits":    4.89,
		"candies":     1.34,
		"short cakes": 6.80,
		"bread":       12.90,
		"cookies":     4.32,
	}
	fmt.Println(menu)
	fmt.Println(menu["short cakes"])
	//looping through the 'menu' maps

	for k, v := range menu {

		fmt.Println(k, "-", v)
	}

	//to show we can use different data types for the keys and values respectively here below is an example

	customerPhoneId := map[int]string{

		9807798: "Mr Suleman",
		9808990: "Mrs Kindess",
		9809008: "Mr Tosin",
		9801000: "Ms Somto",
		9801100: "Mr Solomon",
	}

	fmt.Println(customerPhoneId)
	fmt.Println(customerPhoneId[9809008])

	for l, i := range customerPhoneId {
		fmt.Println(l, "-", i)
	}

}
