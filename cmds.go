package main

import (
	"fmt"
	"github.com/khabirovar/pokedexcli/internal/pokecache"
	"math/rand"
	"os"
)

type Config struct {
	Next     string
	Previous string
	Cache    *pokecache.Cache
	Pokedex  map[string]Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(string, *Config) error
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
		"explore": {
			name:        "explore",
			description: "Displays pokemons in the area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Displays pokemon description",
			callback:    commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Displays list of your catched pokemons",
			callback: commandPokedex,
		},
	}
}

func commandExit(param string, config *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(param string, config *Config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage:\n\n")

	for _, cmd := range initRegister() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(param string, config *Config) error {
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

func commandMapB(param string, config *Config) error {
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

func commandExplore(param string, config *Config) error {
	url := "https://pokeapi.co/api/v2/location-area/" + param
	exploreResponse, err := GetExploreResponse(url, config)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", param)
	fmt.Println("Found Pokemon:")
	for _, enc := range exploreResponse.Encounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}

func commandCatch(param string, config *Config) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", param)
	url := "https://pokeapi.co/api/v2/pokemon/" + param
	pokemon, err := GetPokemonInfo(url, config)
	if err != nil {
		return err
	}
	chance := rand.Intn(100)
	if chance >= 50 {
		fmt.Printf("%s was caught!\n", param)
		config.Pokedex[param] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", param)
	}
	return nil
}

func commandInspect(param string, config *Config) error {
	pokemon, ok := config.Pokedex[param]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Println("Stats:")
	for key, val := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", key, val)
	}
	fmt.Println("Types:")
	for _, val := range pokemon.Types {
		fmt.Printf("  - %s\n", val)
	}
	return nil
}

func commandPokedex(param string, config *Config) error {
	fmt.Println("Your Pokedex:")
	for key := range config.Pokedex {
		fmt.Printf(" - %s\n", key)
	}
	return nil
}
