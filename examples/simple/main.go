package main

import (
	"fmt"

	"github.com/ahn84/yadi"
)

type Greeter interface {
	Greet() string
}

type SimpleGreeter struct{}

func (g *SimpleGreeter) Greet() string {
	return "Hello, World!"
}

func main() {
	di.Bind(func() Greeter {
		return &SimpleGreeter{}
	})

	greeter, err := di.Get[Greeter]()
	if err != nil {
		panic(err)
	}

	fmt.Println(greeter.Greet())
}
