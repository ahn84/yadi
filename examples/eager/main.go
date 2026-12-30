package main

import (
	"fmt"

	"github.com/ahn84/yadi"
)

func main() {
	fmt.Println("Binding eagerly...")
	di.Bind(func() string {
		fmt.Println("String constructor called")
		return "Hello, Eager!"
	}, di.WithEager())
	fmt.Println("Binding done.")

	fmt.Println("Resolving...")
	s, _ := di.Get[string]()
	fmt.Println("Resolved:", s)
}
