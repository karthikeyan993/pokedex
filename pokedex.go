package main

import (
	"fmt"
)

func commandPokedex(config *Config) error {
	if len(config.Pokedex) == 0 {
		fmt.Println("Pokedex is empty!")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for key, _ := range config.Pokedex {
		fmt.Printf("- %s\n", key)
	}
	return nil
}
