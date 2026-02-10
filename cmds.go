package main

import (
	"fmt"
	"github.com/khabirovar/pokedexcli/internal/pokecache"
	"os"
)

type Config struct {
	Next     string
	Previous string
	Cache    *pokecache.Cache
}

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

func initRegister() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next 20 cities",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays pevious 20 cities",
			callback:    commandMapB,
		},
	}
}

func commandExit(config *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *Config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage:\n\n")

	for _, cmd := range initRegister() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(config *Config) error {
	if config.Next == "" {
		return fmt.Errorf("We have reached the ending")
	}
	locationResponse, err := GetLocationResponse(config.Next, config)
	if err != nil {
		return err
	}

	config.Next = locationResponse.Next
	config.Previous = locationResponse.Previous

	for _, city := range locationResponse.Results {
		fmt.Println(city.Name)
	}
	return nil
}

func commandMapB(config *Config) error {
	if config.Previous == "" {
		return fmt.Errorf("We have reached the begining")
	}
	locationResponse, err := GetLocationResponse(config.Previous, config)
	if err != nil {
		return err
	}

	config.Next = locationResponse.Next
	config.Previous = locationResponse.Previous

	for _, city := range locationResponse.Results {
		fmt.Println(city.Name)
	}
	return nil
}
