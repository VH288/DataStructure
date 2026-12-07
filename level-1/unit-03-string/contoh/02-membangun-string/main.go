package main

import (
	"fmt"
	"strings"
)

func main() {
	var b strings.Builder
	for _, bagian := range []string{"Halo", ", ", "Go!"} {
		b.WriteString(bagian)
	}
	fmt.Println(b.String())
}
