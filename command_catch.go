package main

import (
	"errors"
	"fmt"
	"math/rand"

	"github.com/rushice/pokedexcli/internal/pokeapi"
)

type PokemonData struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("There should be only one input, the pokemon to catch")
	}

	catchUrl := "https://pokeapi.co/api/v2/pokemon/" + args[0]
	response := &PokemonData{}

	if err := pokeapi.GetAndUnmarshal(catchUrl, cfg.cache, response); err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", response.Name)
	if rand.Int()%1000 > response.BaseExperience {
		fmt.Printf("%s was caught!\n", response.Name)
		cfg.CaughtPokemon[response.Name] = *response
	} else {
		fmt.Printf("%s escaped!\n", response.Name)
	}
	return nil
}
