package main

import (
	"fmt"

	"github.com/rushice/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config, args ...string) error {

	if cfg.Next != nil {
		cfg.Previous = cfg.currentUrl
		cfg.currentUrl = cfg.Next
	}

	return printMap(cfg)
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == nil {
		fmt.Println("You're on the first page")
		return nil
	}

	cfg.Next = cfg.currentUrl
	cfg.currentUrl = cfg.Previous

	return printMap(cfg)
}

func printMap(cfg *config) error {

	if err := pokeapi.GetAndUnmarshal(*cfg.currentUrl, cfg.cache, cfg); err != nil {
		return err
	}

	for _, v := range cfg.Results {
		fmt.Println(v.Name)
	}

	return nil
}
