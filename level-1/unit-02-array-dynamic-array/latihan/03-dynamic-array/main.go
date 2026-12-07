package main

import "fmt"

func main() {
	a := NewDynamicArray()
	a.Append(10)
	a.Append(20)
	a.Append(30)
	fmt.Println("Len:", a.Len())
	fmt.Println("Cap:", a.Cap())
	value, ok := a.Get(1)
	fmt.Println("Get(1):", value, ok)
}
