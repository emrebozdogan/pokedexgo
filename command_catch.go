package main

import (
	"fmt"
	"math/rand"
)

func CommandCatch(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a pokemon name!")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])

	pokemon, err := cfg.pokeapiClient.CatchPokemon(&args[0])
	if err != nil {
		return err
	}

	chanceOfCatching := rand.Intn(101)

	if pokemon.BaseExperience <= 50 {
		if chanceOfCatching <= 80 {
			fmt.Printf("%s was caught!\n", pokemon.Name)
			fmt.Printf("You may now inspect it with the inspect command.\n")
			cfg.pokemonInventory[pokemon.Name] = pokemon
			return nil
		} else {
			fmt.Printf("%s escaped!\n", pokemon.Name)
			return nil
		}
	} else if pokemon.BaseExperience <= 120 {
		if chanceOfCatching <= 50 {
			fmt.Printf("%s was caught!\n", pokemon.Name)
			fmt.Printf("You may now inspect it with the inspect command.\n")
			cfg.pokemonInventory[pokemon.Name] = pokemon
			return nil
		} else {
			fmt.Printf("%s escaped!\n", pokemon.Name)
			return nil
		}
	} else if pokemon.BaseExperience <= 180 {
		if chanceOfCatching <= 30 {
			fmt.Printf("%s was caught!\n", pokemon.Name)
			fmt.Printf("You may now inspect it with the inspect command.\n")
			cfg.pokemonInventory[pokemon.Name] = pokemon
			return nil
		} else {
			fmt.Printf("%s escaped!\n", pokemon.Name)
			return nil
		}
	} else {
		if chanceOfCatching <= 15 {
			fmt.Printf("%s was caught!\n", pokemon.Name)
			fmt.Printf("You may now inspect it with the inspect command.\n")
			cfg.pokemonInventory[pokemon.Name] = pokemon
			return nil
		} else {
			fmt.Printf("%s escaped!\n", pokemon.Name)
			return nil
		}
	}

}
