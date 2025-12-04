package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
)

type pokemonData struct {
	BaseExperience int `json:"base_experience"`
	Height         int `json:"height"`
	Weight         int `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func fetchAndCachePokemonEntry(config *Config, fullUrl string) (*pokemonData, error) {
	var pokemonData pokemonData
	if val, ok := config.Cache.Get(fullUrl); ok {
		err := json.Unmarshal([]byte(val), &pokemonData)
		if err != nil {
			return nil, err
		}
		return &pokemonData, nil
	}
	resp, err := http.Get(fullUrl)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("error closing response body: %v", err)
		}
	}()
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&pokemonData); err != nil {
		return nil, err
	}
	jsonBytes, err := json.Marshal(pokemonData)
	if err != nil {
		return nil, err
	}
	config.Cache.Add(fullUrl, jsonBytes)
	return &pokemonData, nil
}

func commandCatch(config *Config) error {
	fullUrl := "https://pokeapi.co/api/v2/pokemon/" + config.PokemonName
	pokemon, err := fetchAndCachePokemonEntry(config, fullUrl)
	if err != nil {
		fmt.Printf("Invalid pokemon name\n")
		return nil
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", config.PokemonName)
	if pokemon.BaseExperience > 0 {
		catchChance := 1.0 / (1.0 + float64(pokemon.BaseExperience)/100.0)
		if rand.Float64() < catchChance {
			fmt.Printf("%s was caught!\n", config.PokemonName)
			// Convert pokemonData Stats to PokedexEntry Stats
			stats := make([]struct {
				BaseStat int
				Stat     struct {
					Name string
				}
			}, len(pokemon.Stats))
			for i, stat := range pokemon.Stats {
				stats[i].BaseStat = stat.BaseStat
				stats[i].Stat.Name = stat.Stat.Name
			}

			// Convert pokemonData Types to PokedexEntry Types
			types := make([]struct {
				Type struct {
					Name string
				}
			}, len(pokemon.Types))
			for i, t := range pokemon.Types {
				types[i].Type.Name = t.Type.Name
			}

			config.Pokedex[config.PokemonName] = PokedexEntry{
				Name:           config.PokemonName,
				BaseExperience: pokemon.BaseExperience,
				Height:         pokemon.Height,
				Weight:         pokemon.Weight,
				Stats:          stats,
				Types:          types,
			}
		} else {
			fmt.Printf("%s escaped!\n", config.PokemonName)
		}
	} else {
		return fmt.Errorf("pokemon has no experience data")
	}
	return nil
}
