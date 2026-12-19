package main

import (
	"fmt"
)

func commandHelp(cfg *config, args ...string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, v := range cfg.commandMap {
		fmt.Printf("%s: %s\n", v.name, v.description)
	}
	return nil
}
