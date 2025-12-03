package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/karthikeyan993/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config) error
}

type Config struct {
	Next     string
	Previous string
	Cache    *pokecache.Cache
}

func main() {
	commands := map[string]cliCommand{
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
			description: "Map a location area to a Pokedex",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Map a previous location area to a Pokedex",
			callback:    commandMapBack,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	config := &Config{
		Next:     "https://pokeapi.co/api/v2/location-area/",
		Previous: "",
		Cache:    pokecache.NewCache(5 * time.Minute),
	}
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		if len(input) == 0 {
			continue
		}
		result := cleanInput(input)
		command, ok := commands[result[0]]
		if ok {
			err := command.callback(config)
			if err != nil {
				return
			}
		} else {
			fmt.Println("Unknown command")
		}
		continue
	}
}
