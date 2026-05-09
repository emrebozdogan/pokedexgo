package main

import "fmt"

func CommandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")

	pokedex := cfg.pokemonInventory

	if len(pokedex) == 0 {
		return fmt.Errorf("your inventory is empty right now\nyou haven't catched any pokemons yet")
	}

	for _, val := range pokedex {
		fmt.Printf(" - %s\n", val.Name)
	}

	return nil
}
