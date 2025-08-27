package decorator1

type TomatoTopping struct {
	Pizza IPizza
}

func (c *TomatoTopping) GetPrice() int {
	pizzaPrice := c.Pizza.getPrice()
	return pizzaPrice + 7
}
