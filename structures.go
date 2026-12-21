package main

import (
	"pokedex/grab"
)

type cliCommand struct {
	name string
	description string
	callback func(*config, string) error
}

type config struct {
	State map[string]cliCommand
	Next string
	Previous string
	pokeapiClient grab.HTTPClient
}

type LocationArea struct {
        Count int
        Next string
        Previous string
        Results []NamedAPIResource
}

type Area struct {
        ID                   int                   `json:"id"`
        Name                 string                `json:"name"`
        GameIndex            int                   `json:"game_index"`
        EncounterMethodRates []EncounterMethodRate `json:"encounter_method_rates"`
        Location             NamedAPIResource      `json:"location"`
        Names                []LocalizedName       `json:"names"`
        PokemonEncounters    []PokemonEncounter    `json:"pokemon_encounters"`
}

type NamedAPIResource struct {
	Name string `json:"name"`
    	URL  string `json:"url"`
}

type LocalizedName struct {
    	Name     string           `json:"name"`
    	Language NamedAPIResource `json:"language"`
}

type EncounterMethodRate struct {
    	EncounterMethod NamedAPIResource       `json:"encounter_method"`
    	VersionDetails  []EncounterVersionRate `json:"version_details"`
}

type EncounterVersionRate struct {
    	Rate    int              `json:"rate"`
    	Version NamedAPIResource `json:"version"`
}

type PokemonEncounter struct {
    	Pokemon        NamedAPIResource         `json:"pokemon"`
    	VersionDetails []VersionEncounterDetail `json:"version_details"`
}

type VersionEncounterDetail struct {
    	Version          NamedAPIResource  `json:"version"`
    	MaxChance        int               `json:"max_chance"`
    	EncounterDetails []EncounterDetail `json:"encounter_details"`
}

type EncounterDetail struct {
    	MinLevel        int                `json:"min_level"`
    	MaxLevel        int                `json:"max_level"`
    	Chance          *int               `json:"chance,omitempty"`
   	Method          *NamedAPIResource  `json:"method,omitempty"`
    	ConditionValues []NamedAPIResource `json:"condition_values"`
    	PokemonDetails  *PokemonDetails    `json:"pokemon_details"`
}

type PokemonDetails struct {
    	MinPerfectIVs *int  `json:"min_perfect_ivs,omitempty"`
    	AlwaysShiny   *bool `json:"always_shiny,omitempty"`
    	NeverShiny    *bool `json:"never_shiny,omitempty"`
    	IsAlpha       *bool `json:"is_alpha,omitempty"`
}
