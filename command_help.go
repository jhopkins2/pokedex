package main

import (
	"fmt"
)

func commandHelp(cfg *config, helpParameter string) error {
	registeredCommands := cfg.State
	if len(registeredCommands) == 0 {
		return fmt.Errorf("Error: Number of registered commands is zero")
	}
	fmt.Println("Welcome to the Pokedex!")
	fmt.Print("Usage:\n\n")
	for _, command := range registeredCommands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}

	return nil
}
