package main

import (
	"fmt"
	"log"
	"patterns/facade/facade1"
)

// Facade is a structural design pattern that provides a simplified (but limited) interface to a complex system of classes, library or framework.

func main() {
	fmt.Println()
	walletFacade := facade1.NewWalletFacade("abc", 1234)
	fmt.Println()

	err := walletFacade.AddMoneyToWallet("abc", 1234, 10)
	if err != nil {
		log.Fatalf("Error: %s\n", err.Error())
	}

	fmt.Println()
	err = walletFacade.DeductMoneyFromWallet("abc", 1234, 5)
	if err != nil {
		log.Fatalf("Error: %s\n", err.Error())
	}
}
