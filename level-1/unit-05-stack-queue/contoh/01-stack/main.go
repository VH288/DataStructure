package main

import "fmt"

func main() {
	var data []int
	data = append(data, 10)
	data = append(data, 20)

	for len(data) > 0 {
		top := len(data) - 1
		fmt.Println(data[top])
		data = data[:top]
	}
}
