package decorator1

type CheeseTopping struct {
	Pizza IPizza
}

func (c *CheeseTopping) getPrice() int {
	pizzaPrice := c.Pizza.getPrice()
	return pizzaPrice + 10
}
