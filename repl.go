package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rushice/pokedexcli/internal/pokecache"
)

type config struct {
	commandMap    map[string]cliCommand
	currentUrl    *string
	reapInterval  time.Duration
	cache         *pokecache.Cache
	Count         int        `json:"count"`
	Next          *string    `json:"next"`
	Previous      *string    `json:"previous"`
	Results       []location `json:"results"`
	CaughtPokemon map[string]PokemonData
}

type location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func initConfig(cfg *config) {
	cfg.currentUrl = new("https://pokeapi.co/api/v2/location-area/")
	cfg.reapInterval = 5 * time.Minute
	cfg.cache = pokecache.NewCache(cfg.reapInterval)
	cfg.CaughtPokemon = make(map[string]PokemonData)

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
		"explore": {
			name:        "explore",
			description: "lists all pokemon that can be found in a location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "inpect a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "view your pokedex",
			callback:    commandPokedex,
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
				args := append([]string{}, cleanedInput[1:]...)
				if err := v.callback(cfg, args...); err != nil {
					fmt.Printf("Error occurred: %s", err.Error())
					return
				}
				continue
			}

			println("Unknown command")
		}

		if err := scanner.Err(); err != nil {
			fmt.Printf("Error occurred: %s\n", err)
			return
		}
	}
}
