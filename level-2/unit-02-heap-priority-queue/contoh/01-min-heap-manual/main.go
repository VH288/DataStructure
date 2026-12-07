package main

import "fmt"

func pushMin(data []int, value int) []int {
	data = append(data, value)
	for i := len(data) - 1; i > 0; {
		parent := (i - 1) / 2
		if data[parent] <= data[i] {
			break
		}
		data[parent], data[i] = data[i], data[parent]
		i = parent
	}
	return data
}

// popMin mengasumsikan data berisi setidaknya satu nilai.
func popMin(data []int) (int, []int) {
	value := data[0]
	last := len(data) - 1
	data[0] = data[last]
	data = data[:last]

	for i := 0; i < len(data)/2; {
		child := 2*i + 1
		right := child + 1
		if right < len(data) && data[right] < data[child] {
			child = right
		}
		if data[i] <= data[child] {
			break
		}
		data[i], data[child] = data[child], data[i]
		i = child
	}
	return value, data
}

func main() {
	values := []int{5, 2, 8, 1}
	data := make([]int, 0, len(values))
	for _, value := range values {
		data = pushMin(data, value)
	}

	result := make([]int, 0, len(data))
	for len(data) > 0 {
		var value int
		value, data = popMin(data)
		result = append(result, value)
	}
	fmt.Println(result)
}
