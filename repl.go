package main

import (
	"strings"
	"bufio"
	"fmt"
	"os"
	"slices"
	"pokedex/grab"
)

type cliCommand struct {
	name string
	description string
	callback func(*config) error
}

type config struct {
	State map[string]cliCommand
	Next string
	Previous string
	pokeapiClient grab.HTTPClient
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	trimmed := strings.Fields(lowered)
	return trimmed
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		} 
		
		cleanedCommand := cleanInput(scanner.Text())

		if len(cleanedCommand) == 0 {
			continue
		}

		var found bool

		for k, v := range cfg.State {
			if found = slices.Contains(cleanedCommand, k); found {
				if v.callback == nil {
					fmt.Println("Error: Callback function does not exist.")
					break
				}
				err := v.callback(cfg)
				if err != nil {
					fmt.Println(err)
				}

				break
			}
		}

		if !found {
			fmt.Println("Unknown command")
		}		

	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading command:", err)
	}
}
