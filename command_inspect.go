package main

import "fmt"

func CommandInspect(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("you must provide a pokemon name!")
	}

	if val, ok := cfg.pokemonInventory[args[0]]; ok {
		fmt.Printf("Name: %v\nHeight: %d\nWeight: %d\nStats:\n", val.Name, val.Height, val.Weight)
		for _, stats := range val.Stats {
			fmt.Printf(" -%s: %d\n", stats.Stat.Name, stats.BaseStat)
		}
		fmt.Println("Types:")
		for _, types := range val.Types {
			fmt.Printf(" - %s\n", types.Type.Name)
		}
	} else {
		return fmt.Errorf("you didn't catch this pokemon yet")
	}

	return nil
}
