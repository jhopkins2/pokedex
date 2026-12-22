package main

import (
	"fmt"
	"errors"
	"net/url"
	"encoding/json"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("Must provide a single pokemon")
	}

	pokemonName := args[0]

	escapedPokemon, e := url.JoinPath(urlPokemon, pokemonName)
	if e != nil {
		return fmt.Errorf("URL Error: Could not join Pokemon to the URL, %v", e)
	}

	data, err := cfg.pokeapiClient.PlainGrab(escapedPokemon)
	if err != nil {
		return err
	}

	var pokemon Pokemon 
	if err := json.Unmarshal(data, &pokemon); err != nil {
		return fmt.Errorf("Data Decoding Error: %v", err)
	}

	var baseExp int
	if pokemon.BaseExp != nil {
		baseExp = *pokemon.BaseExp
	} else {
		baseExp = 100
	}

	roll := rand.Intn(baseExp) + 1
	captureChance := (float64(roll) / float64(baseExp)) * 100.0
	
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	if captureChance >= (100.0 - standardBallChance) {
		fmt.Printf("%s was caught!\n", pokemon.Name)
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	cfg.caughtPokemon[pokemon.Name] = pokemon

	return nil
}
