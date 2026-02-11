package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	config := Config{
		Next:     "https://pokeapi.co/api/v2/location-area?offset=0&limit=20",
		Previous: "",
		Cache:    nil,
		Pokedex:  make(map[string]Pokemon),
	}
	register := initRegister()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		line := cleanInput(scanner.Text())
		cmd := line[0]
		if _, ok := register[cmd]; !ok {
			fmt.Println("Unknown command")
			continue
		}
		var param string
		if len(line) >= 2 {
			param = line[1]
		} else {
			param = ""
		}
		err := register[cmd].callback(param, &config)
		if err != nil {
			fmt.Println(err)
		}
	}
}
