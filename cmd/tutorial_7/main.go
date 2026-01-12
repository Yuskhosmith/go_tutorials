package main

import "fmt"

func main() {
	var p *int32 = new(int32)
	var i int32
	fmt.Println("The value p points to is:", *p)
	fmt.Println("The value of i is:", i)
	p = &i
	*p = 10
	fmt.Println("The value p points to is:", *p)
	fmt.Println("The value of i is:", i)
}
