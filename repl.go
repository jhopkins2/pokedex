package main

import (
	"strings"
	"bufio"
	"fmt"
	"os"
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

		command, ok := cfg.State[cleanedCommand[0]]
		if !ok {
			fmt.Println("Unknown Command")
			continue
		}

		if command.callback == nil {
			fmt.Println("Error: Callback function does not exist.")
			break
		}

		var err error

		if len(cleanedCommand) > 1 {
			err = command.callback(cfg, cleanedCommand[1])
		} else {
			err = command.callback(cfg, "")
		}

		if err != nil {
			fmt.Println(err)
		}
	
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading command:", err)
	}
}
