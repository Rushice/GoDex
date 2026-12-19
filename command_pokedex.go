package main

func commandPokedex(cfg *config, args ...string) error {
	println("Your Pokedex:")
	for k, _ := range cfg.CaughtPokemon {
		println("  - " + k)
	}
	return nil
}
