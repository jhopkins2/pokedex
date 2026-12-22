package main

import (
	"strings"
	"bufio"
	"fmt"
	"os"
)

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
		
		args := []string{}
		if len(cleanedCommand) > 1 {
			args = cleanedCommand[1:]
		}

		if command.callback == nil {
			fmt.Println("Error: Callback function does not exist.")
			continue
		}

		err := command.callback(cfg, args...)

		if err != nil {
			fmt.Println(err)
		}
	
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading command:", err)
	}
}
