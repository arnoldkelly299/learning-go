package main

import (
	"strings"
)

// func that returns multiple vaLUES
// well but in deed long story short we just want to take the first two letters of two names or rather their initials and turn it to capital letters

func getInitials(n string) (string, string) {
	s := strings.ToUpper(n)
	names := strings.Split(s, " ")

	var initails []string
	for _, v := range names {
		initails = append(initails, v[:1])
	}
	if len(initails) > 1 {
		return initails[0], initails[1]
	}

	return initails[0], "_"
}
