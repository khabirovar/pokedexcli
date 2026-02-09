package main

import (
	"fmt"
	"bufio"
	"os"
)

func main() {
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
		register[cmd].callback()
	}
}
