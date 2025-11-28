package main

import "fmt"

func candb() {
	//boolean cases

	age := 45.0

	fmt.Println(age >= 50)
	fmt.Println(age <= 50)
	fmt.Println(age == 45)
	fmt.Println(age != 50)

	//conditional expressions

	if age >= 18.0 && age < 50 {
		fmt.Println("[ACCESS GRANTED!🟢]")
		fmt.Println("You are eligble, proceed!")
	} else if age >= 17.5 && age < 18 {
		fmt.Println("[MAJOR RESTRICTIONS APPLIED!🟡]")
		fmt.Println("It remains 6 months so youll be allowed but with restrictions!")
	} else if age >= 50 && age < 130 {
		fmt.Println("[FULL ACCESS GRANTED!🟢🟢]")
		fmt.Println("You are a Snr Citizen. Full Acess given!")
	} else if age > 130 {
		fmt.Println("[RARE APPLICANT DETECTED!🟢🟢🟢]")

		fmt.Println("Are you everlasting??? Wow we usually dont get these rare visitors. Please this way. Press 'Start' to continue ...")
	} else {
		fmt.Println("[MINOR DETECTED!⚠️🔴]")

		fmt.Println("Sorry kid, you're a minor !")
	}

}
