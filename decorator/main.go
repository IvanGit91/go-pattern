package main

import (
	"fmt"
	"patterns/decorator/decorator1"
)

// Decorator is a structural pattern that allows adding new behaviors to objects dynamically by placing them inside special wrapper objects, called decorators.

func main() {

	pizza := &decorator1.VeggieMania{}

	//Add cheese topping
	pizzaWithCheese := &decorator1.CheeseTopping{
		Pizza: pizza,
	}

	//Add tomato topping
	pizzaWithCheeseAndTomato := &decorator1.TomatoTopping{
		Pizza: pizzaWithCheese,
	}

	fmt.Printf("Price of veggeMania with tomato and cheese topping is %d\n", pizzaWithCheeseAndTomato.GetPrice())
}
