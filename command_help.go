package main

import "fmt"

func commandHelp(cfg *config, args ...string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	fmt.Println()

	commands := getCommands()

	for command, info := range commands {
		fmt.Printf("%s: %s\n", command, info.description)
	}
	return nil
}
