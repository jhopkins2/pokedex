package main

const (
	urlLocationArea = "https://pokeapi.co/api/v2/location-area"
	urlPokemon = "https://pokeapi.co/api/v2/pokemon"
	standardBallChance = 25.0
)

func commandState() map[string]cliCommand{
	return map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the Pokedex.\n\tUsage: exit\n",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Display descriptions of available commands.\n\tUsage: help\n",
			callback: commandHelp,
		},
		"map": {
			name: "map",
			description: "Gets the 20 regions of Pokemon.\n\tUsage: map\n",
			callback: commandMap,
		},
		"mapb": {
			name: "mapb",
			description: "Gets the 20 previous regions of Pokemon.\n\tUsage: mapb\n",
			callback: commandMapB,
		},
		"explore": {
			name: "explore",
			description: "Explore an area to find pokemon.\n\tUsage: explore <area>\n",
			callback: commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Catch a pokemon.\n\tUsage: catch <pokemon>\n",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "Examine a pokemon's stats.\n\tUsage: inspect <pokemon>\n",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Desplay the Pokemon caught\n\tUsage: pokedex",
			callback: commandPokedex,
		},
	}
}
