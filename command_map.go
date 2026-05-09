package main

import "fmt"

func commandMap(cfg *config, args ...string) error {
	locationArea, err := cfg.pokeapiClient.ListLocations(cfg.Next)
	if err != nil {
		return err
	}
	cfg.Next = locationArea.Next
	cfg.Previous = locationArea.Previous
	for _, value := range locationArea.Results {
		fmt.Println(value.Name)
	}

	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == nil {
		fmt.Println("You're on the first page")
		return nil
	}
	locationArea, err := cfg.pokeapiClient.ListLocations(cfg.Previous)
	if err != nil {
		return err
	}
	cfg.Next = locationArea.Next
	cfg.Previous = locationArea.Previous
	for _, value := range locationArea.Results {
		fmt.Println(value.Name)
	}

	return nil
}
