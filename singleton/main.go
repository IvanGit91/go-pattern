package main

import (
	"fmt"
	"patterns/singleton/singleton1"
)

// Singleton is a creational design pattern, which ensures that only one object of its kind exists and provides a single point of access to it for any other code.

func main() {

	for i := 0; i < 30; i++ {
		go singleton1.GetInstance()
	}

	// Scanln is similar to Scan, but stops scanning at a newline and
	// after the final item there must be a newline or EOF.
	fmt.Scanln()
}
