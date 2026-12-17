package main

import (
	"strings"
	"bufio"
	"fmt"
	"os"
	"slices"
)

type cliCommand struct {
	name string
	description string
	callback func() error
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	trimmed := strings.Fields(lowered)
	return trimmed
}

var registeredCommands map[string]cliCommand

func startRepl() {
	registeredCommands = map[string]cliCommand{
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
	}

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

		for k, v := range registeredCommands {
			if found = slices.Contains(cleanedCommand, k); found {
				if v.callback == nil {
					fmt.Println("Error: Callback function does not exist.")
					break
				}
				err := v.callback()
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
