package main

import (
	"errors"
	"fmt"

	"github.com/rushice/pokedexcli/internal/pokeapi"
)

type exploreResponse struct {
	Location struct {
		Name string `json:"name"`
	} `json:"location"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("There should only be one input, the location to explore\n")
	}

	exploreUrl := "https://pokeapi.co/api/v2/location-area/" + args[0]
	response := &exploreResponse{}

	if err := pokeapi.GetAndUnmarshal(exploreUrl, cfg.cache, response); err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", response.Location.Name)
	if len(response.PokemonEncounters) > 0 {
		fmt.Printf("Found Pokemon:\n")
	}
	for _, v := range response.PokemonEncounters {
		fmt.Println("- " + v.Pokemon.Name)
	}
	return nil
}
