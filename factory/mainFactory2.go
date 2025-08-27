package main

import (
	"fmt"
	"patterns/factory/factory2"
)

//Factory Method is a creational design pattern that provides an interface for creating objects in a superclass, but allows subclasses to alter the type of objects that will be created.

func main() {
	ak47, _ := factory2.GetGun("ak47")
	musket, _ := factory2.GetGun("musket")

	printDetails(ak47)
	printDetails(musket)
}

func printDetails(g factory2.IGun) {
	fmt.Printf("Gun: %s", g.GetName())
	fmt.Println()
	fmt.Printf("Power: %d", g.GetPower())
	fmt.Println()
}
