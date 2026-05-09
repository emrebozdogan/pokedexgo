package main

import (
	"time"

	"github.com/emrebozdogan/pokedexgo/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Second)
	cfg := &config{
		pokeapiClient:    pokeClient,
		pokemonInventory: map[string]pokeapi.RootPokemon{},
	}
	startRepl(cfg)
}
