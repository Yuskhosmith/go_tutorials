package main

import "fmt"

type gasEngine struct {
	mpg     uint8
	gallons uint8
}

type engine interface {
	milesLeft() uint8
}

func (e gasEngine) milesLeft() uint8 {
	return e.gallons * e.mpg
}

func canMakeIt(e engine, miles uint8) {
	if miles <= e.milesLeft() {
		fmt.Println("You can make it!")
	} else {
		fmt.Println("You cannot make it.")
	}
}

func main() {
	var myEngine gasEngine = gasEngine{mpg: 25, gallons: 15}
	myEngine.mpg = 30
	fmt.Println(myEngine.mpg, myEngine.gallons)
	fmt.Println("Miles left:", myEngine.milesLeft())
	canMakeIt(myEngine, 50)
}
