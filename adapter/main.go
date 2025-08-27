package main

import "patterns/adapter/adapter1"

// Adapter is a structural design pattern, which allows incompatible objects to collaborate.
// The Adapter acts as a wrapper between two objects. It catches calls for one object and transforms them to format and interface recognizable by the second object.

func main() {

	client := &adapter1.Client{}
	mac := &adapter1.Mac{}

	client.InsertLightningConnectorIntoComputer(mac)

	windowsMachine := &adapter1.Windows{}
	windowsMachineAdapter := &adapter1.WindowsAdapter{
		WindowMachine: windowsMachine,
	}

	client.InsertLightningConnectorIntoComputer(windowsMachineAdapter)
}
