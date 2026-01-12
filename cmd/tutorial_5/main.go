package main

import (
	"fmt"
	"strings"
)

func main() {
	var myString = []rune("résumé")
	var indexed = myString[0]
	fmt.Printf("%v, %T\n", indexed, indexed)
	for i, v := range myString {
		fmt.Println(i, v)
	}
	fmt.Printf("The length of 'myString' is %v\n", len(myString))

	var myRune = 'a'
	fmt.Printf("myRune = %v\n", myRune)

	var strSlice = []string{"s", "u", "b", "s", "t", "r", "i", "n", "g"}
	var catStr = ""
	var strBuilder strings.Builder
	for i := range strSlice {
		catStr += strSlice[i]               // inefficient string concatenation
		strBuilder.WriteString(strSlice[i]) // efficient string concatenation
	}
	var efficientStr = strBuilder.String()
	fmt.Printf("%v\n", efficientStr)
	fmt.Printf("%v\n", catStr)
}
