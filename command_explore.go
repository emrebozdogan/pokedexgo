package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("you must provide a location area name!")
	}

	pokemonsList, err := cfg.pokeapiClient.ListPokemons(&args[0])
	if err != nil {
		return err
	}

	for _, pokemonEncounters := range pokemonsList.PokemonEncounters {
		fmt.Printf(" - %v\n", pokemonEncounters.Pokemon.Name)
	}

	return nil
}
