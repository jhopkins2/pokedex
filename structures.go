package main

import (
	"pokedex/grab"
)

type cliCommand struct {
	name string
	description string
	callback func(*config, ...string) error
}

type config struct {
	State map[string]cliCommand
	Next string
	Previous string
	pokeapiClient grab.HTTPClient
	caughtPokemon map[string]Pokemon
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

type Pokemon struct {
	ID 			int			`json:"id"`
	Name			string			`json:"name"`
	BaseExp			*int			`json:"base_experience"`
	Height			*int			`json:"height"`
	IsDefault		*bool			`json:"is_default"`
	Order			*int			`json:"order"`
	Weight			*int			`json:"weight"`
	Abilities		[]PokemonAbility	`json:"abilities"`
	PastAbilities		[]PastPokemonAbility	`json:"past_abilities"`
	Forms			[]NamedAPIResource	`json:"forms"`
	GameIndices		[]GenerationGameIndex	`json:"game_indices"`
	HeldItems		[]PokemonItems		`json:"held_items"`
	LocationEncounters	string			`json:"location_area_encounters"`
	Moves			[]PokemonMove		`json:"moves"`
	Species			NamedAPIResource	`json:"species"`
	Sprite			PokemonSprite		`json:"sprites"`
	Cries			PokemonCries		`json:"cries"`
	Stats			[]PokemonStats		`json:"stats"`
	PastStats		[]PokemonPrevStats	`json:"past_stats"`
	Types			[]PokemonType		`json:"types"`
	PastTypes		[]PokemonPastType	`json:"past_types"`
}

type PokemonAbility struct {
	IsHidden		*bool			`json:"is_hidden"`
	Slot			int			`json:"slot"`
	Ability			*NamedAPIResource	`json:"ability"`
}

type PastPokemonAbility struct {
	Abilities		[]PokemonAbility	`json:"abilities"`
	Generation		NamedAPIResource	`json:"generation"`
}

type GenerationGameIndex struct {
	GameIndex		int			`json:"game_index"`
	Version			NamedAPIResource	`json:"version"`
}

type PokemonItems struct {
	Item			NamedAPIResource	`json:"item"`
	VersionDetails		[]ItemDetail		`json:"version_details"`
}

type ItemDetail struct {
	Rarity			int			`json:"rarity"`
	Version			NamedAPIResource	`json:"version"`
}

type PokemonMove struct {
	Move			NamedAPIResource	`json:"move"`
	VersionGroupDetails	[]PokemonMoveVersion	`json:"version_group_details"`
}

type PokemonMoveVersion struct {
	LevelLearnedAt		int			`json:"level_learned_at"`
	MoveLearnMethod		NamedAPIResource	`json:"move_learn_method"`
	VersionGroup		NamedAPIResource	`json:"version_group"`
	Order			*int			`json:"order"`
	EnhancementLevel	*int			`json:"enhancement_level"`
}

type PokemonSprite struct {
	FrontDefault		*string			`json:"front_default"`
	FrontShiny		*string			`json:"front_shiny"`
	FrontFemale		*string			`json:"front_female"`
	FrontShinyFemale	*string			`json:"front_shiny_female"`
	BackDefault		*string			`json:"back_default"`
	BackShiny		*string			`json:"back_shiny"`
	BackFemale		*string			`json:"back_female"`
	BackShinyFemale		*string			`json:"back_shiny_female"`
	Other			struct{
			DreamWorld	struct{
				FrontDefault		*string	`json:"front_default"`
				FrontFemale		*string	`json:"front_female"`
			}		`json:"dream_world"`
			Home		struct{
				FrontDefault		*string	`json:"front_default"`
				FrontFemale		*string	`json:"front_female"`
				FrontShiny		*string	`json:"front_shiny"`
				FrontShinyFemale	*string	`json:"front_shiny_female"`
			}		`json:"home"`
			Showdown	struct{
				FrontDefault		*string `json:"front_default"`
				FrontFemale		*string	`json:"front_female"`
				FrontShiny		*string	`json:"front_shiny"`
				FrontShinyFemale	*string	`json:"front_shiny_female"`
				BackDefault		*string	`json:"back_default"`
				BackFemale		*string	`json:"back_female"`
				BackShiny		*string	`json:"back_shiny"`
				BackShineFemale		*string	`json:"back_shiny_female"`
			}		`json:"showdown"`
			OfficialArtwork 	struct{
				FrontDefault		*string	`json:"front_default"`
				FrontShiny		*string	`json:"front_shiny"`
				Versions	map[string]interface{} `json:"versions"`
			}		`json:"official-artwork"`
	}	`json:"other"`
	Versions		map[string]interface{}	`json:"versions"`
}

type PokemonCries struct {
	Latest		*string		`json:"latest"`
	Legacy		*string		`json:"legacy"`
}

type PokemonStats struct	{
	BaseStat	int			`json:"base_stat"`
	Effort		int			`json:"effort"`
	Stat		NamedAPIResource	`json:"stat"`
}

type PokemonPrevStats struct {
	Generation	NamedAPIResource	`json:"generation"`
	Stats		[]PokemonStats		`json:"stats"`
}

type PokemonType struct {
	Slot		int			`json:"slot"`
	Type		NamedAPIResource	`json:"type"`
}

type PokemonPastType struct {
	Generation	NamedAPIResource	`json:"generation"`
	Types		[]PokemonType			`json:"types"`
}
