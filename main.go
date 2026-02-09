package main

import (
	"fmt"
	"bufio"
	"os"
)
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		line := cleanInput(scanner.Text())
		cmd := line[0]
		fmt.Printf("Your command was: %s\n", cmd)
	}
}
