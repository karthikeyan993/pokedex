package main

import "fmt"

func commandInspect(config *Config) error {
	pokemonAttributes, ok := config.Pokedex[config.PokemonName]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Println("Name:", pokemonAttributes.Name)
	fmt.Println("Height:", pokemonAttributes.Height)
	fmt.Println("Weight:", pokemonAttributes.Weight)
	if len(pokemonAttributes.Stats) > 0 {
		fmt.Println("Stats:")
		for i, _ := range pokemonAttributes.Stats {
			fmt.Printf("-%s: %d\n", pokemonAttributes.Stats[i].Stat.Name, pokemonAttributes.Stats[i].BaseStat)
		}
	}
	if len(pokemonAttributes.Types) > 0 {
		fmt.Println("Types:")
		for i, _ := range pokemonAttributes.Types {
			fmt.Printf("- %s\n", pokemonAttributes.Types[i].Type.Name)
		}
	}
	return nil
}
