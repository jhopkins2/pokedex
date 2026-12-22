package main

import (
	"fmt"
	"net/url"
	"encoding/json"
	"errors"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("You must provide a single location name")
	}

	location := args[0]

	escapedLocation, e := url.JoinPath(urlLocationArea, location)
	if e != nil {
		return fmt.Errorf("URL Error: Could not join location, %v", e)
	}

	data, err := cfg.pokeapiClient.PlainGrab(escapedLocation)
	if err != nil {
		return err
	}

	var areas Area

        if err := json.Unmarshal(data, &areas); err != nil {
                return fmt.Errorf("Data Decoding Error: %v", err)
        }

	fmt.Printf("Exploring %s...\n", location)
	fmt.Println("Found Pokemon:")

	for _, p := range areas.PokemonEncounters {
		fmt.Printf(" - %s\n", p.Pokemon.Name)
	}
	
	return nil
}
