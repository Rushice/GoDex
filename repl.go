package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type config struct {
	commandMap map[string]cliCommand
	currentUrl *string
	Count      int        `json:"count"`
	Next       *string    `json:"next"`
	Previous   *string    `json:"previous"`
	Results    []location `json:"results"`
}

type location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func initConfig(cfg *config) {
	cfg.currentUrl = new("https://pokeapi.co/api/v2/location-area/")

	cfg.commandMap = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "displays areas in the pokemon world!",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "displays previous map",
			callback:    commandMapb,
		},
	}
}

func cleanInput(text string) []string {
	splits := strings.Split(text, " ")
	var result []string
	for _, s := range splits {
		if len(s) > 0 {
			result = append(result, strings.ToLower(s))
		}
	}
	return result
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	initConfig(cfg)
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			inputText := scanner.Text()
			cleanedInput := cleanInput(inputText)
			if v, ok := cfg.commandMap[cleanedInput[0]]; ok {
				if err := v.callback(cfg); err != nil {
					fmt.Printf("Error occurred: %s", err.Error())
					return
				}
				continue
			}

			println("Unknown command")
		}

		if err := scanner.Err(); err != nil {
			fmt.Printf("Error occurred: %s", err.Error())
			return
		}
	}
}
