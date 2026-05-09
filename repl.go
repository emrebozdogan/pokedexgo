package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/emrebozdogan/pokedexgo/internal/pokeapi"
)

type config struct {
	pokeapiClient    pokeapi.Client
	Next             *string
	Previous         *string
	pokemonInventory map[string]pokeapi.RootPokemon
}
type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex >")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		commands := getCommands()
		commandName := words[0]
		command, ok := commands[commandName]
		if !ok {
			fmt.Print("Unknown command\n")
			continue
		} else {
			err := command.callback(cfg, words[1:]...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}

	}
}

func cleanInput(text string) []string {
	lowerText := strings.ToLower(text)
	cleanText := strings.Fields(lowerText)
	return cleanText
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "help",
			description: "Displays the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays the pokemons in the given location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Tries to catch the given pokemon",
			callback:    CommandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Show info about the given catched pokemon",
			callback:    CommandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Shows your catched pokemon inventory",
			callback:    CommandPokedex,
		},
	}
}
