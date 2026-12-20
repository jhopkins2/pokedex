package main

import (
	"fmt"
	"encoding/json"
	"pokedex/grab"
)

type Area struct {
	Name string
	Url string
}

type LocationArea struct {
	Count int
	Next string
	Previous string
	Results []Area
}

func commandMap(cfg *config, mapParameter string) error {

	data, err := cfg.pokeapiClient.GrabSearch(urlLocationArea, cfg.Next)
	if err != nil {
		return err
	}

	result, err := decodeLocationArea(cfg, data)
	if err != nil {
		return err
	}

	for _, area := range result.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMapB(cfg *config, mapbParameter string) error {
	
	data, err := cfg.pokeapiClient.GrabSearch(urlLocationArea, cfg.Previous)
	if err != nil {
		return err
	}

	result, err := decodeLocationArea(cfg, data)
	if err != nil {
		return err
	}

	for _, area := range result.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func decodeLocationArea(cfg *config, data []byte) (LocationArea, error) {
	var locAreas LocationArea
	
	if err := json.Unmarshal(data, &locAreas); err != nil {
		return LocationArea{}, fmt.Errorf("Data Decoding Error: %v", err)
	}

	next, err := grab.ParseSearchParameters(locAreas.Next)
	if err != nil {
		return LocationArea{}, err
	}
	cfg.Next = next
	
	previous, err := grab.ParseSearchParameters(locAreas.Previous)
	if err != nil {
		return LocationArea{}, err
	}
	cfg.Previous = previous
	
	return locAreas, nil
}
