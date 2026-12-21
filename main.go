package main

import (
	"pokedex/grab"
	"time"
)

func main() {

	pokeClient := grab.NewClient(5 * time.Second, 5 * time.Minute)

	cfg := config {
		State: map[string]cliCommand{
			"exit": {
				name: "exit",
				description: "Exit the Pokedex",
				callback: commandExit,
			},
			"help": {
				name: "help",
				description: "Display a help message",
				callback: commandHelp,
			},
			"map": {
				name: "map",
				description: "Gets the 20 Location Areas of Pokemon",
				callback: commandMap,
			},
			"mapb": {
				name: "mapb",
				description: "Gets the 20 previous location areas of Pokemon",
				callback: commandMapB,
			},
			"explore": {
				name: "explore",
				description: "Explore an area returning the found pokemon",
				callback: commandExplore,
			},
		},
		Next: "",
		Previous: "",
		pokeapiClient: pokeClient,
	}
	startRepl(&cfg)
}
