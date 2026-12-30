package main

import (
	"fmt"

	"github.com/ahn84/yadi"
)

type Counter interface {
	Increment()
	Count() int
}

type SimpleCounter struct {
	count int
}

func (c *SimpleCounter) Increment() {
	c.count++
}

func (c *SimpleCounter) Count() int {
	return c.count
}

func main() {
	// Singleton by default
	di.Bind(func() Counter {
		return &SimpleCounter{}
	})

	// Transient
	di.BindNamedTransient("transient", func() Counter {
		return &SimpleCounter{}
	})

	c1, _ := di.Get[Counter]()
	c1.Increment()
	fmt.Printf("Singleton counter 1: %d\n", c1.Count())

	c2, _ := di.Get[Counter]()
	c2.Increment()
	fmt.Printf("Singleton counter 2: %d\n", c2.Count())

	tc1, _ := di.GetNamed[Counter]("transient")
	tc1.Increment()
	fmt.Printf("Transient counter 1: %d\n", tc1.Count())

	tc2, _ := di.GetNamed[Counter]("transient")
	tc2.Increment()
	fmt.Printf("Transient counter 2: %d\n", tc2.Count())
}
