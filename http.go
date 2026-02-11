package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/khabirovar/pokedexcli/internal/pokecache"
)

type Location struct {
	Name string `json:name`
	Url  string `json:url`
}

type LocationResponse struct {
	Count    int        `json:count`
	Next     string     `json:next`
	Previous string     `json:previous`
	Results  []Location `json:results`
}

func GetLocationResponse(url string, config *Config) (LocationResponse, error) {
	if config.Cache == nil {
		config.Cache = pokecache.NewCache(10 * time.Second)
	}

	value, ok := config.Cache.Get(url)
	body := bytes.NewReader(value)

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return LocationResponse{}, fmt.Errorf("Error getting response: %w", err)
		}
		defer res.Body.Close()

		value, err = io.ReadAll(res.Body)
		if err != nil {
			return LocationResponse{}, fmt.Errorf("Error converting body to bytes: %w", err)
		}
		body = bytes.NewReader(value)
		config.Cache.Add(url, value)
	}

	var locationResponse LocationResponse
	err := json.NewDecoder(body).Decode(&locationResponse)
	if err != nil {
		return LocationResponse{}, fmt.Errorf("Json decoding error: %w", err)
	}

	return locationResponse, nil
}

type PokemonEntry struct {
	Name string `json:"name"`
}

type Encounter struct {
	Pokemon PokemonEntry `json:"pokemon"`
}

type ExploreResponse struct {
	Encounters []Encounter `json:"pokemon_encounters"`
}

func GetExploreResponse(url string, config *Config) (ExploreResponse, error) {
	if config.Cache == nil {
		config.Cache = pokecache.NewCache(10 * time.Second)
	}

	value, ok := config.Cache.Get(url)
	body := bytes.NewReader(value)

	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return ExploreResponse{}, nil
		}
		defer res.Body.Close()

		value, err = io.ReadAll(res.Body)
		if err != nil {
			return ExploreResponse{}, fmt.Errorf("Error converting body to bytes: %w", err)
		}
		body = bytes.NewReader(value)
		config.Cache.Add(url, value)
	}

	var exploreResponse ExploreResponse
	err := json.NewDecoder(body).Decode(&exploreResponse)
	if err != nil {
		return ExploreResponse{}, err
	}

	return exploreResponse, nil
}
