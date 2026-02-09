package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Config struct {
	Next     string
	Previous string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

type Location struct {
	Name string `json:name`
	Url  string `json:url`
}

type LocationResponse struct {
	Count    int        `json:count`
	Next     string     `json:next`
	Previous string     `json:previous`
	Results  []Location `json:results`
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
	url := config.Next
	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Error getting response: %w", err)
	}
	defer res.Body.Close()

	var locationResponse LocationResponse
	err = json.NewDecoder(res.Body).Decode(&locationResponse)
	if err != nil {
		return fmt.Errorf("Json decoding error: %w", err)
	}

	config.Next = locationResponse.Next
	config.Previous = locationResponse.Previous

	for _, city := range locationResponse.Results {
		fmt.Println(city.Name)
	}
	return nil
}
