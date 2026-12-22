package main

import (
	"pokedex/grab"
	"time"
)

func main() {

	pokeClient := grab.NewClient(5 * time.Second, 5 * time.Minute)

	cfg := config {
		State: commandState(),
		Next: "",
		Previous: "",
		pokeapiClient: pokeClient,
		caughtPokemon: make(map[string]Pokemon),
	}

	startRepl(&cfg)
}
