package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type pokeLocation struct {
	Count    int         `json:"count"`
	Next     string      `json:"next"`
	Previous string      `json:"previous"`
	Results  []locResult `json:"results"`
}

type locResult struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func fetchAndCacheLocation(config *Config, url string) (*pokeLocation, error) {
	var result pokeLocation

	if val, ok := config.Cache.Get(url); ok {
		err := json.Unmarshal(val, &result)
		if err != nil {
			return nil, err
		}
		return &result, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			log.Printf("error closing response body: %v", err)
		}
	}()

	decoder := json.NewDecoder(res.Body)
	if err = decoder.Decode(&result); err != nil {
		return nil, err
	}

	jsonBytes, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	config.Cache.Add(url, jsonBytes)

	return &result, nil
}

func commandMap(config *Config) error {
	result, err := fetchAndCacheLocation(config, config.Next)
	if err != nil {
		log.Fatal(err)
	}

	config.Previous = result.Previous
	config.Next = result.Next
	for _, loc := range result.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapBack(config *Config) error {
	if config.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	result, err := fetchAndCacheLocation(config, config.Previous)
	if err != nil {
		log.Fatal(err)
	}

	config.Previous = result.Previous
	config.Next = result.Next
	for _, loc := range result.Results {
		fmt.Println(loc.Name)
	}
	return nil
}
