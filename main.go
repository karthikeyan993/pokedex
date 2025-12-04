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
	Next        string
	Previous    string
	Cache       *pokecache.Cache
	Location    string
	PokemonName string
	Pokedex     map[string]PokedexEntry
}

type PokedexEntry struct {
	Name           string
	BaseExperience int
	Height         int
	Weight         int
	Stats          []struct {
		BaseStat int
		Stat     struct {
			Name string
		}
	}
	Types []struct {
		Type struct {
			Name string
		}
	}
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
		"explore": {
			name:        "explore",
			description: "Explore all pokemon in a location ",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all the pokemons caught",
			callback:    commandPokedex,
		},
	}
	scanner := bufio.NewScanner(os.Stdin)
	config := &Config{
		Next:     "https://pokeapi.co/api/v2/location-area/",
		Previous: "",
		Cache:    pokecache.NewCache(5 * time.Minute),
		Pokedex:  make(map[string]PokedexEntry),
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
			if result[0] == "explore" {
				if len(result) > 1 {
					config.Location = result[1]
				} else {
					fmt.Println("Invalid location")
					continue
				}
			}
			if result[0] == "catch" {
				if len(result) > 1 {
					config.PokemonName = result[1]
				} else {
					fmt.Println("Invalid pokemon name")
					continue
				}
			}
			if result[0] == "inspect" {
				if len(result) > 1 {
					config.PokemonName = result[1]
				} else {
					fmt.Println("Invalid pokemon name")
					continue
				}
			}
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
