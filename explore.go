package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type pokemonByArea struct {
	PokemonEncounter []pokemonDetails `json:"pokemon_encounters"`
}

type pokemonDetails struct {
	Pokemon pokemon `json:"pokemon"`
}

type pokemon struct {
	Name string `json:"name"`
}

func fetchAndCachePokemon(config *Config, fullUrl string) (*pokemonByArea, error) {
	var pokByArea pokemonByArea
	if val, ok := config.Cache.Get(fullUrl); ok {
		err := json.Unmarshal([]byte(val), &pokByArea)
		if err != nil {
			return nil, err
		}
		return &pokByArea, nil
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
	if err := decoder.Decode(&pokByArea); err != nil {
		return nil, err
	}
	jsonBytes, err := json.Marshal(pokByArea)
	if err != nil {
		return nil, err
	}
	config.Cache.Add(fullUrl, jsonBytes)
	return &pokByArea, nil
}

func commandExplore(config *Config) error {
	var fullUrl string
	fullUrl = config.Next + config.Location
	pokeByArea, err := fetchAndCachePokemon(config, fullUrl)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", config.Location)
	if len(pokeByArea.PokemonEncounter) == 0 {
		fmt.Println("No Pokemon Found")
		return nil
	}
	fmt.Println("Found Pokemon:")
	for _, poke := range pokeByArea.PokemonEncounter {
		fmt.Printf("- %s\n", poke.Pokemon.Name)
	}

	return nil
}
